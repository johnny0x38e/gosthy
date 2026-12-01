//go:build !darwin || ios

package app

import "github.com/egoist/mygo"

func watchMainTrafficLights(*mygo.Window)     {}
func watchSettingsTrafficLights(*mygo.Window) {}
func syncMainTrafficLights(*mygo.Window)      {}
