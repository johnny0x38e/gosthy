package main

import (
	"encoding/json"
	"os"
	"testing"
)

// The GUI bundle stays Gosthy.app (mygo.json name). Linux packages and
// disk images use the lowercase slug gosthy; the session daemon is named
// separately (Gosthy Server).
func TestMygoIdentity(t *testing.T) {
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Name       string `json:"name"`
		Slug       string `json:"slug"`
		Identifier string `json:"identifier"`
		MacOS      struct {
			DMGTitle string `json:"dmgTitle"`
		} `json:"macos"`
		Linux struct {
			Webview *bool    `json:"webview"`
			Command []string `json:"command"`
		} `json:"linux"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if c.Name != "Gosthy" {
		t.Errorf("name %q, want Gosthy (Gosthy.app)", c.Name)
	}
	if c.Slug != "gosthy" {
		t.Errorf("slug %q, want gosthy", c.Slug)
	}
	if c.Identifier != "dev.gosthy.app" {
		t.Errorf("identifier %q", c.Identifier)
	}
	if c.MacOS.DMGTitle != "Gosthy" {
		t.Errorf("macos.dmgTitle %q, want Gosthy", c.MacOS.DMGTitle)
	}
	if c.Linux.Webview == nil || *c.Linux.Webview {
		t.Error("linux.webview: want false for native UI")
	}
	if len(c.Linux.Command) != 1 || c.Linux.Command[0] != "gosthy" {
		t.Errorf("linux.command %q, want [gosthy]", c.Linux.Command)
	}
}
