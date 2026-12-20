// Package tui presents application files, environment variables, and AI agent files.
//
// Bubble Tea calls Model.Update when an event arrives and Model.View when it
// needs to draw the terminal. Model holds the state shared by these two methods.
// Update returns commands for work such as reading a preview or opening an
// editor; the results arrive later as messages to Update.
//
// To follow an interaction, start in model.go. Update handles background results
// and terminal resizing, then sends input to routing.go. That file decides which
// screen receives keys and mouse events, and which screen View draws. Help and
// dialogs can appear above a screen without discarding its input or selection.
//
// Each screen keeps its own behavior: browse.go handles configuration browsing,
// agentconfig.go handles the agent tree, search.go handles file search, and
// environment.go handles variable browsing and forms. mouse.go translates
// positions into selections within those screens.
package tui
