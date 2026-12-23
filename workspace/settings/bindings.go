// Desktop action names and defaults from Quiet 0.2.16, src/shortcuts.rs, app.rs and editor/keymap.rs.
package settings

import mygo "github.com/egoist/mygo/ui"

// Brackets are valid native keys but aren't accepted by the accelerator parser.
func shortcut(raw string) (mygo.KeyShortcut, error) {
	switch raw {
	case "CmdOrCtrl+[":
		return mygo.KeyShortcut{Mods: mygo.Cmd, Key: mygo.KeyBracketLeft}, nil
	case "CmdOrCtrl+]":
		return mygo.KeyShortcut{Mods: mygo.Cmd, Key: mygo.KeyBracketRight}, nil
	}
	return mygo.ParseKeyShortcut(raw)
}

var bindings = []struct{ group, label, shortcut string }{
	{"global", "quickNote", "Alt+Space"},
	{"global", "openLastUsedDocument", "CmdOrCtrl+Alt+Space"},
	{"global", "showHideQuiet", ""},
	{"appAndWindow", "newDocument", "CmdOrCtrl+n"},
	{"appAndWindow", "newNoteWindow", "CmdOrCtrl+Shift+n"},
	{"appAndWindow", "closeWindow", "CmdOrCtrl+Shift+w"},
	{"appAndWindow", "newTab", "CmdOrCtrl+t"},
	{"appAndWindow", "closeTab", "CmdOrCtrl+w"},
	{"appAndWindow", "reopenClosedTab", "CmdOrCtrl+Shift+t"},
	{"appAndWindow", "showNextTab", "Ctrl+tab"},
	{"appAndWindow", "showPreviousTab", "Ctrl+Shift+tab"},
	{"appAndWindow", "tab1", "CmdOrCtrl+1"},
	{"appAndWindow", "tab2", "CmdOrCtrl+2"},
	{"appAndWindow", "tab3", "CmdOrCtrl+3"},
	{"appAndWindow", "tab4", "CmdOrCtrl+4"},
	{"appAndWindow", "tab5", "CmdOrCtrl+5"},
	{"appAndWindow", "tab6", "CmdOrCtrl+6"},
	{"appAndWindow", "tab7", "CmdOrCtrl+7"},
	{"appAndWindow", "tab8", "CmdOrCtrl+8"},
	{"appAndWindow", "lastTab", "CmdOrCtrl+9"},
	{"appAndWindow", "hideQuiet", "CmdOrCtrl+h"},
	{"appAndWindow", "minimizeWindow", "CmdOrCtrl+m"},
	{"appAndWindow", "toggleFullScreen", "Ctrl+CmdOrCtrl+f"},
	{"appAndWindow", "openSettings", "CmdOrCtrl+,"},
	{"appAndWindow", "showHideSidebar", "CmdOrCtrl+Alt+b"},
	{"appAndWindow", "revealInSidebar", "CmdOrCtrl+Shift+b"},
	{"appAndWindow", "toggleDarkMode", "Ctrl+CmdOrCtrl+d"},
	{"appAndWindow", "back", "CmdOrCtrl+["},
	{"appAndWindow", "forward", "CmdOrCtrl+]"},
	{"appAndWindow", "enclosingFolder", "Alt+up"},
	{"appAndWindow", "documentSearch", "CmdOrCtrl+j"},
	{"appAndWindow", "showShortcuts", "CmdOrCtrl+/"},
	{"appAndWindow", "focusNextArea", "f6"},
	{"appAndWindow", "focusPreviousArea", "Shift+f6"},
	{"document", "copyPath", ""},
	{"document", "copyRelativePath", ""},
	{"document", "toggleFocusMode", ""},
	{"document", "openMarkdownFile", "CmdOrCtrl+o"},
	{"document", "addFolder", "CmdOrCtrl+Shift+o"},
	{"document", "importDocument", "CmdOrCtrl+Shift+i"},
	{"document", "saveDocument", "CmdOrCtrl+s"},
	{"document", "editMode", "Ctrl+Alt+e"},
	{"document", "readingMode", "Ctrl+Alt+v"},
	{"document", "typewriterMode", ""},
	{"document", "zoomTextIn", "CmdOrCtrl+="},
	{"document", "zoomTextOut", "CmdOrCtrl+-"},
	{"document", "actualTextSize", "CmdOrCtrl+0"},
	{"document", "paragraphFocus", "CmdOrCtrl+Shift+f"},
	{"document", "findInDocument", "CmdOrCtrl+f"},
	{"document", "findAndReplace", "CmdOrCtrl+Shift+h"},
	{"edit", "undo", "CmdOrCtrl+z"},
	{"edit", "redo", "CmdOrCtrl+Shift+z"},
	{"edit", "copy", "CmdOrCtrl+c"},
	{"edit", "copyMarkdown", "CmdOrCtrl+Shift+c"},
	{"edit", "vimMode", "CmdOrCtrl+Shift+j"},
	{"edit", "cut", "CmdOrCtrl+x"},
	{"edit", "paste", "CmdOrCtrl+v"},
	{"edit", "selectAll", "CmdOrCtrl+a"},
	{"edit", "pastePlain", "CmdOrCtrl+Shift+v"},
	{"edit", "formatJSON", "Alt+Shift+m"},
	{"edit", "compactJSON", "Alt+Shift+n"},
	{"edit", "insertLink", "CmdOrCtrl+k"},
	{"edit", "insertReminder", "CmdOrCtrl+Alt+w"},
	{"edit", "moveCurrentBlockUp", "Ctrl+Shift+up"},
	{"edit", "moveCurrentBlockDown", "Ctrl+Shift+down"},
	{"edit", "toggleTaskCompletion", "CmdOrCtrl+enter"},
	{"edit", "comment", "CmdOrCtrl+Alt+m"},
	{"textStyles", "toggleBold", "CmdOrCtrl+b"},
	{"textStyles", "italic", "CmdOrCtrl+i"},
	{"textStyles", "underline", "CmdOrCtrl+u"},
	{"textStyles", "strikethrough", "CmdOrCtrl+Shift+x"},
	{"textStyles", "inlineCode", "CmdOrCtrl+Ctrl+c"},
	{"textStyles", "applyLastTextAndBackgroundColors", "CmdOrCtrl+Alt+h"},
	{"textStyles", "copyFormat", "CmdOrCtrl+Ctrl+Shift+c"},
	{"textStyles", "pasteFormat", "CmdOrCtrl+Ctrl+Shift+v"},
	{"textStyles", "myColors1", "Ctrl+Alt+1"},
	{"textStyles", "myColors2", "Ctrl+Alt+2"},
	{"textStyles", "myColors3", "Ctrl+Alt+3"},
	{"textStyles", "myColors4", "Ctrl+Alt+4"},
	{"textStyles", "myColors5", "Ctrl+Alt+5"},
	{"textStyles", "myColors6", "Ctrl+Alt+6"},
	{"textStyles", "myColors7", "Ctrl+Alt+7"},
	{"textStyles", "myColors8", "Ctrl+Alt+8"},
	{"paragraphsAndBlocks", "body", "CmdOrCtrl+Alt+0"},
	{"paragraphsAndBlocks", "shortcutHeading1", "CmdOrCtrl+Alt+1"},
	{"paragraphsAndBlocks", "shortcutHeading2", "CmdOrCtrl+Alt+2"},
	{"paragraphsAndBlocks", "shortcutHeading3", "CmdOrCtrl+Alt+3"},
	{"paragraphsAndBlocks", "shortcutHeading4", "CmdOrCtrl+Alt+4"},
	{"paragraphsAndBlocks", "shortcutHeading5", "CmdOrCtrl+Alt+5"},
	{"paragraphsAndBlocks", "heading6", "CmdOrCtrl+Alt+6"},
	{"paragraphsAndBlocks", "heading7", "CmdOrCtrl+Alt+7"},
	{"paragraphsAndBlocks", "heading8", "CmdOrCtrl+Alt+8"},
	{"paragraphsAndBlocks", "heading9", "CmdOrCtrl+Alt+9"},
	{"paragraphsAndBlocks", "numberedList", "CmdOrCtrl+Shift+7"},
	{"paragraphsAndBlocks", "bulletedList", "CmdOrCtrl+Shift+8"},
	{"paragraphsAndBlocks", "toDoList", "CmdOrCtrl+Alt+t"},
	{"paragraphsAndBlocks", "codeBlockType", "CmdOrCtrl+Alt+c"},
	{"paragraphsAndBlocks", "quote", "CmdOrCtrl+Shift+."},
	{"paragraphsAndBlocks", "divider", "CmdOrCtrl+Alt+s"},
	{"paragraphsAndBlocks", "insertTable", "CmdOrCtrl+Alt+a"},
	{"paragraphsAndBlocks", "selectNextMatch", "CmdOrCtrl+d"},
	{"paragraphsAndBlocks", "splitSelectionIntoLines", "Alt+Shift+i"},
	{"paragraphsAndBlocks", "addCursorAbove", "CmdOrCtrl+Alt+up"},
	{"paragraphsAndBlocks", "addCursorBelow", "CmdOrCtrl+Alt+down"},
	{"paragraphsAndBlocks", "alignLeft", "CmdOrCtrl+Shift+l"},
	{"paragraphsAndBlocks", "alignCenter", "CmdOrCtrl+Shift+e"},
	{"paragraphsAndBlocks", "alignRight", "CmdOrCtrl+Shift+r"},
	{"paragraphsAndBlocks", "justify", ""},
}

// The label keys are stable even when the displayed shortcut changes languages.
func tabShortcut(key string) bool {
	switch key {
	case "newTab", "closeTab", "reopenClosedTab", "showNextTab", "showPreviousTab", "lastTab", "tab1", "tab2", "tab3", "tab4", "tab5", "tab6", "tab7", "tab8":
		return true
	}
	return false
}
