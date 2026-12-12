//go:build !windows

package main

import "errors"

type shortcutManager struct{}

func newShortcutManager(fn func()) *shortcutManager { return &shortcutManager{} }
func (s *shortcutManager) Start() error             { return errors.New("Windows only") }
func (s *shortcutManager) Stop()                    {}
func startupSupported() bool                        { return false }
func startupEnabled() bool                          { return false }
func setStartup(bool) error                         { return errors.New("Windows only") }
