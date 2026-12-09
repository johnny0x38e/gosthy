//go:build windows

package sysauth

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows confirms the user with Windows Hello (face, fingerprint or PIN)
// through WinRT's UserConsentVerifier, whose interop interface takes the
// window the prompt belongs to. An account without Windows Hello, or a
// policy that turns it off, gets the Windows credential prompt for the
// current user instead, whose password LogonUserW checks.
const needsPassword = false

var (
	combase                  = windows.NewLazySystemDLL("combase.dll")
	procRoInitialize         = combase.NewProc("RoInitialize")
	procRoUninitialize       = combase.NewProc("RoUninitialize")
	procRoGetActivationFact  = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString  = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString  = combase.NewProc("WindowsDeleteString")
	credui                   = windows.NewLazySystemDLL("credui.dll")
	procCredUIPromptWindows  = credui.NewProc("CredUIPromptForWindowsCredentialsW")
	procCredUnPackAuthBuffer = credui.NewProc("CredUnPackAuthenticationBufferW")
	advapi32                 = windows.NewLazySystemDLL("advapi32.dll")
	procLogonUserW           = advapi32.NewProc("LogonUserW")
)

var (
	// IID_IUserConsentVerifierInterop (userconsentverifierinterop.h).
	iidUserConsentVerifierInterop = windows.GUID{
		Data1: 0x39e050c3, Data2: 0x4e74, Data3: 0x441a,
		Data4: [8]byte{0x8d, 0xc0, 0xb8, 0x11, 0x04, 0xdf, 0x94, 0x9c},
	}
	// IAsyncOperation<UserConsentVerificationResult>, the parameterized
	// interface's IID that WinRT derives from its signature.
	iidAsyncVerification = windows.GUID{
		Data1: 0xfd596ffd, Data2: 0x2318, Data3: 0x558f,
		Data4: [8]byte{0x9d, 0xbe, 0xd2, 0x1d, 0xf4, 0x37, 0x64, 0xa5},
	}
	// IID_IAsyncInfo.
	iidAsyncInfo = windows.GUID{
		Data1: 0x00000036, Data2: 0x0000, Data3: 0x0000,
		Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
)

// Vtable slots: IUnknown's three, IInspectable's three, then the
// interface's own methods in declaration order.
const (
	slotQueryInterface   = 0
	slotRelease          = 2
	slotRequestForWindow = 6 // IUserConsentVerifierInterop
	slotAsyncStatus      = 7 // IAsyncInfo::get_Status
	slotAsyncErrorCode   = 8 // IAsyncInfo::get_ErrorCode
	slotAsyncClose       = 10
	slotGetResults       = 8 // IAsyncOperation<T>::GetResults
)

// UserConsentVerificationResult.
const (
	verified             = 0
	deviceNotPresent     = 1
	notConfiguredForUser = 2
	disabledByPolicy     = 3
	canceled             = 6
)

// AsyncStatus.
const (
	asyncStarted   = 0
	asyncCompleted = 1
	asyncCanceled  = 2
)

const (
	roInitMultithreaded = 1
	rpcEChangedMode     = 0x80010106
	errorCancelled      = 1223
	errorLogonFailure   = 1326
	// CREDUIWIN_ENUMERATE_CURRENT_USER offers the signed-in user's own
	// credential alone.
	creduiwinEnumerateCurrentUser = 0x200
	credPackProtectedCredentials  = 0x1
	logon32LogonInteractive       = 2
	logon32ProviderDefault        = 0
	// The most CREDUI takes for each part (wincred.h).
	maxUserName = 513
	maxDomain   = 337
	maxPassword = 257
	// credentialAttempts bounds the credential prompt's retries after a
	// wrong password, after which Gosthy's own Unlock button asks again.
	credentialAttempts = 5
)

// comObject is a COM interface pointer: its first word is the vtable.
type comObject struct{ vtbl *[16]uintptr }

// call calls the method in slot. Like LazyProc.Call, it keeps what its
// uintptr arguments point to alive and in place until it returns.
//
//go:uintptrescapes
func (o *comObject) call(slot int, args ...uintptr) uintptr {
	r, _, errno := syscall.SyscallN(o.vtbl[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	ignore(errno) // COM methods answer with their HRESULT
	return r
}

// sys calls a function of the system that answers with its result, an
// HRESULT, a BOOL or an error code, rather than the thread's last error.
//
//go:uintptrescapes
func sys(p *windows.LazyProc, args ...uintptr) uintptr {
	r, _, err := p.Call(args...)
	ignore(err)
	return r
}

// ignore discards an error that says nothing the result does not.
func ignore(error) {}

func (o *comObject) release() {
	if o != nil {
		o.call(slotRelease)
	}
}

func failed(hr uintptr) bool { return int32(hr) < 0 }

func available() error {
	if err := procCredUIPromptWindows.Find(); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return nil
}

func authenticate(req Request, done func(error)) {
	go func() {
		// The prompts block until the user answers: keep them off the UI
		// thread, on a thread of their own for COM.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		result, err := verifyHello(req)
		switch {
		case err == nil && result == verified:
			done(nil)
		case err == nil && result == canceled:
			done(ErrCanceled)
		case err != nil || result == deviceNotPresent || result == notConfiguredForUser ||
			result == disabledByPolicy:
			// No Windows Hello here: ask for the account's password.
			done(verifyPassword(req))
		default:
			// Busy, or too many attempts: Windows Hello has said why.
			done(ErrFailed)
		}
	}()
}

// verifyHello asks Windows Hello through
// IUserConsentVerifierInterop::RequestVerificationForWindowAsync, on a
// multithreaded apartment, and waits for its answer by polling IAsyncInfo
// rather than implementing a completion handler.
func verifyHello(req Request) (int32, error) {
	if err := procRoInitialize.Find(); err != nil {
		return 0, err
	}
	hr := sys(procRoInitialize, roInitMultithreaded)
	switch {
	case !failed(hr):
		defer sys(procRoUninitialize)
	case uint32(hr) != rpcEChangedMode:
		return 0, fmt.Errorf("RoInitialize: %#x", uint32(hr))
	}
	class, err := newHString("Windows.Security.Credentials.UI.UserConsentVerifier")
	if err != nil {
		return 0, err
	}
	defer deleteHString(class)
	var interop *comObject
	hr = sys(procRoGetActivationFact, class, uintptr(unsafe.Pointer(&iidUserConsentVerifierInterop)),
		uintptr(unsafe.Pointer(&interop)))
	if failed(hr) || interop == nil {
		return 0, fmt.Errorf("UserConsentVerifier: %#x", uint32(hr))
	}
	defer interop.release()
	message, err := newHString(req.Reason)
	if err != nil {
		return 0, err
	}
	defer deleteHString(message)
	var op *comObject
	hr = interop.call(slotRequestForWindow, req.Window, message, uintptr(unsafe.Pointer(&iidAsyncVerification)),
		uintptr(unsafe.Pointer(&op)))
	if failed(hr) || op == nil {
		return 0, fmt.Errorf("RequestVerificationForWindowAsync: %#x", uint32(hr))
	}
	defer op.release()
	var info *comObject
	hr = op.call(slotQueryInterface, uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(&info)))
	if failed(hr) {
		return 0, fmt.Errorf("IAsyncInfo: %#x", uint32(hr))
	}
	defer info.release()
	defer info.call(slotAsyncClose)
	var status int32
	for {
		if hr = info.call(slotAsyncStatus, uintptr(unsafe.Pointer(&status))); failed(hr) {
			return 0, fmt.Errorf("IAsyncInfo.Status: %#x", uint32(hr))
		}
		if status != asyncStarted {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	switch status {
	case asyncCompleted:
		var result int32
		if hr = op.call(slotGetResults, uintptr(unsafe.Pointer(&result))); failed(hr) {
			return 0, fmt.Errorf("GetResults: %#x", uint32(hr))
		}
		return result, nil
	case asyncCanceled:
		return canceled, nil
	}
	var code int32
	info.call(slotAsyncErrorCode, uintptr(unsafe.Pointer(&code)))
	return 0, fmt.Errorf("Windows Hello: %#x", uint32(code))
}

func newHString(s string) (uintptr, error) {
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var h uintptr
	hr := sys(procWindowsCreateString, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&h)))
	if failed(hr) {
		return 0, fmt.Errorf("WindowsCreateString: %#x", uint32(hr))
	}
	return h, nil
}

func deleteHString(h uintptr) { sys(procWindowsDeleteString, h) }

// credUIInfo is CREDUI_INFOW.
type credUIInfo struct {
	size    uint32
	parent  uintptr
	message *uint16
	caption *uint16
	banner  uintptr
}

// verifyPassword shows the Windows credential prompt for the signed-in
// user and checks what it returns with LogonUserW, until the password is
// right, the user cancels, or credentialAttempts run out. Only a logon of
// the user running Gosthy unlocks: the prompt lets another account be
// typed in.
func verifyPassword(req Request) error {
	if err := procCredUIPromptWindows.Find(); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	message, err := windows.UTF16PtrFromString(req.Reason)
	if err != nil {
		return err
	}
	caption, err := windows.UTF16PtrFromString("Gosthy")
	if err != nil {
		return err
	}
	info := credUIInfo{parent: req.Window, message: message, caption: caption}
	info.size = uint32(unsafe.Sizeof(info))
	var authErr uintptr
	for range credentialAttempts {
		var pkg uint32
		var buf unsafe.Pointer
		var size uint32
		var save int32
		r := sys(procCredUIPromptWindows, uintptr(unsafe.Pointer(&info)), authErr, uintptr(unsafe.Pointer(&pkg)),
			0, 0, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&save)),
			creduiwinEnumerateCurrentUser)
		switch r {
		case 0:
		case errorCancelled:
			return ErrCanceled
		default:
			return fmt.Errorf("%w: CredUIPromptForWindowsCredentials: %d", ErrUnavailable, r)
		}
		ok := logonAsCurrentUser(buf, size)
		clear(unsafe.Slice((*byte)(buf), size))
		windows.CoTaskMemFree(buf)
		if ok {
			return nil
		}
		authErr = errorLogonFailure
	}
	return ErrFailed
}

// logonAsCurrentUser unpacks the credential prompt's buffer and reports
// whether it names the user running Gosthy with the right password.
func logonAsCurrentUser(buf unsafe.Pointer, size uint32) bool {
	user := make([]uint16, maxUserName)
	domain := make([]uint16, maxDomain)
	password := make([]uint16, maxPassword)
	defer clear(password)
	unpack := func(flags uintptr) bool {
		userN, domainN, passwordN := uint32(len(user)), uint32(len(domain)), uint32(len(password))
		r := sys(procCredUnPackAuthBuffer, flags, uintptr(buf), uintptr(size),
			uintptr(unsafe.Pointer(&user[0])), uintptr(unsafe.Pointer(&userN)),
			uintptr(unsafe.Pointer(&domain[0])), uintptr(unsafe.Pointer(&domainN)),
			uintptr(unsafe.Pointer(&password[0])), uintptr(unsafe.Pointer(&passwordN)))
		return r != 0
	}
	// The prompt may encrypt the password for the user; the protected
	// flag decrypts it, and a plain buffer unpacks without.
	if !unpack(credPackProtectedCredentials) && !unpack(0) {
		return false
	}
	name, dom := windows.UTF16ToString(user), windows.UTF16ToString(domain)
	if before, after, found := strings.Cut(name, `\`); dom == "" && found {
		name, dom = after, before
	}
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	var domPtr *uint16
	if dom != "" {
		if domPtr, err = windows.UTF16PtrFromString(dom); err != nil {
			return false
		}
	}
	var token windows.Token
	r := sys(procLogonUserW, uintptr(unsafe.Pointer(namePtr)), uintptr(unsafe.Pointer(domPtr)),
		uintptr(unsafe.Pointer(&password[0])), logon32LogonInteractive, logon32ProviderDefault,
		uintptr(unsafe.Pointer(&token)))
	if r == 0 {
		return false
	}
	defer func() { ignore(token.Close()) }()
	return sameUser(token)
}

// sameUser reports whether token belongs to the user running Gosthy.
func sameUser(token windows.Token) bool {
	theirs, err := token.GetTokenUser()
	if err != nil {
		return false
	}
	ours, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false
	}
	return windows.EqualSid(theirs.User.Sid, ours.User.Sid)
}
