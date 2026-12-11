// Package jserr holds the JavaScript error kinds the ports raise, named like the source's error classes.
package jserr

// TypeError is JS TypeError.
type TypeError struct{ Msg string }

func (e TypeError) Error() string { return "TypeError: " + e.Msg }
func (TypeError) Kind() string    { return "TypeError" }

// Error is a plain JS Error.
type Error struct{ Msg string }

func (e Error) Error() string { return "Error: " + e.Msg }
func (Error) Kind() string    { return "Error" }

// RangeError is JS RangeError.
type RangeError struct{ Msg string }

func (e RangeError) Error() string { return "RangeError: " + e.Msg }
func (RangeError) Kind() string    { return "RangeError" }
