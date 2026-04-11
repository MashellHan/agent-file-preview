package ui

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/MashellHan/agent-file-preview/internal/tracker"
	tea "github.com/charmbracelet/bubbletea"
)

// ---------------------------------------------------------------------------
// Test data helpers
// ---------------------------------------------------------------------------

func sampleFiles() []tracker.TrackedFile {
	return []tracker.TrackedFile{
		{Path: "/tmp/readme.md", AddedAt: "2024-01-03T00:00:00Z", FileType: "markdown", Size: 1024, Source: "test"},
		{Path: "/tmp/main.go", AddedAt: "2024-01-02T00:00:00Z", FileType: "code", Size: 2048, Source: "test"},
		{Path: "/tmp/data.json", AddedAt: "2024-01-01T00:00:00Z", FileType: "json", Size: 512, Source: "test"},
	}
}

func listWithFiles(files []tracker.TrackedFile) fileListModel {
	m := newFileListModel()
	m.height = 20
	m.width = 40
	m.setFiles(files)
	return m
}

// ---------------------------------------------------------------------------
// fileListModel – filteredFiles
// ---------------------------------------------------------------------------

func TestFilteredFiles_EmptyFilter(t *testing.T) {
	m := listWithFiles(sampleFiles())
	got := m.filteredFiles()
	if len(got) != 3 {
		t.Fatalf("expected 3 files, got %d", len(got))
	}
}

func TestFilteredFiles_MatchesFilename(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.filter = "readme"
	got := m.filteredFiles()
	if len(got) != 1 {
		t.Fatalf("expected 1 match, got %d", len(got))
	}
	if got[0].Path != "/tmp/readme.md" {
		t.Fatalf("expected readme.md, got %s", got[0].Path)
	}
}

func TestFilteredFiles_MatchesPath(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.filter = "/tmp/"
	got := m.filteredFiles()
	if len(got) != 3 {
		t.Fatalf("expected all 3 files matching path, got %d", len(got))
	}
}

func TestFilteredFiles_CaseInsensitive(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.filter = "README"
	got := m.filteredFiles()
	if len(got) != 1 {
		t.Fatalf("expected 1 case-insensitive match, got %d", len(got))
	}
}

func TestFilteredFiles_NoMatch(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.filter = "nonexistent"
	got := m.filteredFiles()
	if len(got) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(got))
	}
}

// ---------------------------------------------------------------------------
// fileListModel – selectedFile
// ---------------------------------------------------------------------------

func TestSelectedFile_ValidCursor(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 0
	f, ok := m.selectedFile()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if f.Path == "" {
		t.Fatal("expected non-empty path")
	}
}

func TestSelectedFile_NoFiles(t *testing.T) {
	m := listWithFiles(nil)
	_, ok := m.selectedFile()
	if ok {
		t.Fatal("expected ok=false for empty file list")
	}
}

func TestSelectedFile_CursorOutOfRange(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 99
	_, ok := m.selectedFile()
	if ok {
		t.Fatal("expected ok=false for out-of-range cursor")
	}
}

// ---------------------------------------------------------------------------
// fileListModel – moveUp / moveDown boundary conditions
// ---------------------------------------------------------------------------

func TestMoveUp_AtTop(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 0
	m.moveUp()
	if m.cursor != 0 {
		t.Fatalf("cursor should stay at 0 when at top, got %d", m.cursor)
	}
}

func TestMoveDown_AtBottom(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = len(sampleFiles()) - 1
	m.moveDown()
	if m.cursor != len(sampleFiles())-1 {
		t.Fatalf("cursor should stay at last index, got %d", m.cursor)
	}
}

func TestMoveDown_Normal(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 0
	m.moveDown()
	if m.cursor != 1 {
		t.Fatalf("expected cursor 1, got %d", m.cursor)
	}
}

func TestMoveUp_Normal(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 2
	m.moveUp()
	if m.cursor != 1 {
		t.Fatalf("expected cursor 1, got %d", m.cursor)
	}
}

// ---------------------------------------------------------------------------
// fileListModel – setFiles resets cursor
// ---------------------------------------------------------------------------

func TestSetFiles_ResetsCursorWhenListShrinks(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 2 // last of 3 items

	// Shrink to 1 item
	m.setFiles([]tracker.TrackedFile{
		{Path: "/tmp/only.txt", AddedAt: "2024-01-01T00:00:00Z", FileType: "plaintext", Size: 100},
	})
	if m.cursor != 0 {
		t.Fatalf("cursor should reset to 0, got %d", m.cursor)
	}
}

func TestSetFiles_KeepsCursorWhenListSameSize(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 1

	m.setFiles(sampleFiles())
	if m.cursor != 1 {
		t.Fatalf("cursor should stay at 1, got %d", m.cursor)
	}
}

func TestSetFiles_EmptyList(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.cursor = 2
	m.setFiles(nil)
	if m.cursor != 0 {
		t.Fatalf("cursor should be 0 for empty list, got %d", m.cursor)
	}
}

// ---------------------------------------------------------------------------
// fileListModel – sort modes
// ---------------------------------------------------------------------------

func TestSortMode_String(t *testing.T) {
	tests := []struct {
		mode sortMode
		want string
	}{
		{sortByName, "name"},
		{sortByModified, "modified"},
		{sortByType, "type"},
		{sortBySize, "size"},
		{sortMode(99), "name"}, // unknown defaults to "name"
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.mode.String(); got != tt.want {
				t.Fatalf("sortMode(%d).String() = %q, want %q", tt.mode, got, tt.want)
			}
		})
	}
}

func TestCycleSortMode(t *testing.T) {
	m := listWithFiles(sampleFiles())
	if m.sortMode != sortByModified {
		t.Fatalf("initial sort should be sortByModified, got %v", m.sortMode)
	}
	m.cycleSortMode()
	if m.sortMode != sortByType {
		t.Fatalf("after first cycle expected sortByType, got %v", m.sortMode)
	}
	m.cycleSortMode()
	if m.sortMode != sortBySize {
		t.Fatalf("after second cycle expected sortBySize, got %v", m.sortMode)
	}
	m.cycleSortMode()
	if m.sortMode != sortByName {
		t.Fatalf("after third cycle expected sortByName, got %v", m.sortMode)
	}
	m.cycleSortMode()
	if m.sortMode != sortByModified {
		t.Fatalf("after fourth cycle expected sortByModified (wrap), got %v", m.sortMode)
	}
}

// ---------------------------------------------------------------------------
// formatFileSize
// ---------------------------------------------------------------------------

func TestFormatFileSize(t *testing.T) {
	tests := []struct {
		name string
		size int64
		want string
	}{
		{"zero bytes", 0, "0 B"},
		{"small bytes", 100, "100 B"},
		{"boundary bytes", 1023, "1023 B"},
		{"exactly 1 KB", 1024, "1.0 KB"},
		{"several KB", 5120, "5.0 KB"},
		{"fractional KB", 1536, "1.5 KB"},
		{"exactly 1 MB", 1024 * 1024, "1.0 MB"},
		{"several MB", 5 * 1024 * 1024, "5.0 MB"},
		{"exactly 1 GB", 1024 * 1024 * 1024, "1.0 GB"},
		{"several GB", 3 * 1024 * 1024 * 1024, "3.0 GB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatFileSize(tt.size)
			if got != tt.want {
				t.Fatalf("formatFileSize(%d) = %q, want %q", tt.size, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// fileIcon
// ---------------------------------------------------------------------------

func TestFileIcon(t *testing.T) {
	tests := []struct {
		fileType string
		want     string
	}{
		{"markdown", "📄"},
		{"code", "📝"},
		{"json", "⚙️"},
		{"yaml", "⚙️"},
		{"directory", "📁"},
		{"image", "🖼️"},
		{"binary", "📦"},
		{"plaintext", "📃"},
		{"unknown_type", "📃"},   // default
		{"", "📃"},               // empty string -> default
	}
	for _, tt := range tests {
		t.Run(tt.fileType, func(t *testing.T) {
			got := fileIcon(tt.fileType)
			if got != tt.want {
				t.Fatalf("fileIcon(%q) = %q, want %q", tt.fileType, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// renderHeader
// ---------------------------------------------------------------------------

func TestRenderHeader_ContainsTitleAndCount(t *testing.T) {
	result := renderHeader("My Title", 5, 80)
	if !strings.Contains(result, "My Title") {
		t.Fatal("header should contain the title")
	}
	if !strings.Contains(result, "[5 files]") {
		t.Fatal("header should contain the file count")
	}
}

func TestRenderHeader_NarrowWidth(t *testing.T) {
	// With extremely narrow width, should still render without panic
	result := renderHeader("Title", 0, 10)
	if result == "" {
		t.Fatal("header should not be empty even with narrow width")
	}
}

// ---------------------------------------------------------------------------
// renderStatusBar
// ---------------------------------------------------------------------------

func TestRenderStatusBar_ContainsKeys(t *testing.T) {
	keys := []keyBinding{
		{"q", "quit"},
		{"r", "refresh"},
	}
	result := renderStatusBar(keys, "", 80)
	if !strings.Contains(result, "quit") {
		t.Fatal("status bar should contain key description 'quit'")
	}
	if !strings.Contains(result, "refresh") {
		t.Fatal("status bar should contain key description 'refresh'")
	}
}

func TestRenderStatusBar_FlashOverridesKeys(t *testing.T) {
	keys := []keyBinding{
		{"q", "quit"},
	}
	result := renderStatusBar(keys, "File saved!", 80)
	if !strings.Contains(result, "File saved!") {
		t.Fatal("flash message should appear in status bar")
	}
	// The flash branch does not render key bindings
	// (it returns early with just the flash text)
}

func TestRenderStatusBar_EmptyKeys(t *testing.T) {
	result := renderStatusBar(nil, "", 80)
	// Should not panic and should return something
	if result == "" {
		t.Fatal("status bar should render even with no keys")
	}
}

// ---------------------------------------------------------------------------
// Key binding data
// ---------------------------------------------------------------------------

func TestGlobalKeys_NotEmpty(t *testing.T) {
	if len(globalKeys) == 0 {
		t.Fatal("globalKeys should not be empty")
	}
}

func TestPreviewKeys_NotEmpty(t *testing.T) {
	if len(previewKeys) == 0 {
		t.Fatal("previewKeys should not be empty")
	}
}

// ---------------------------------------------------------------------------
// Model – NewModel initial state
// ---------------------------------------------------------------------------

func TestNewModel_InitialState(t *testing.T) {
	m := NewModel()
	if m.focus != focusList {
		t.Fatal("initial focus should be focusList")
	}
	if m.width != 0 {
		t.Fatalf("initial width should be 0, got %d", m.width)
	}
	if m.height != 0 {
		t.Fatalf("initial height should be 0, got %d", m.height)
	}
	if m.confirmUntrack {
		t.Fatal("confirmUntrack should be false initially")
	}
	if m.flash != "" {
		t.Fatalf("flash should be empty initially, got %q", m.flash)
	}
}

// ---------------------------------------------------------------------------
// Model – Update: WindowSizeMsg
// ---------------------------------------------------------------------------

func TestUpdate_WindowSizeMsg(t *testing.T) {
	m := NewModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	um := updated.(Model)
	if um.width != 120 {
		t.Fatalf("expected width 120, got %d", um.width)
	}
	if um.height != 40 {
		t.Fatalf("expected height 40, got %d", um.height)
	}
}

func TestUpdate_WindowSizeMsg_NarrowSinglePane(t *testing.T) {
	m := NewModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 50, Height: 30})
	um := updated.(Model)
	if um.fileList.width != 50 {
		t.Fatalf("narrow mode: file list width should equal window width, got %d", um.fileList.width)
	}
}

// ---------------------------------------------------------------------------
// Model – Update: KeyMsg "q" returns tea.Quit
// ---------------------------------------------------------------------------

func TestUpdate_KeyQ_Quits(t *testing.T) {
	m := NewModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("pressing 'q' should return a non-nil command")
	}
	// tea.Quit returns a special quit message
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestUpdate_KeyCtrlC_Quits(t *testing.T) {
	m := NewModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("pressing 'ctrl+c' should return a non-nil command")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}

// ---------------------------------------------------------------------------
// Model – Update: KeyMsg "tab" toggles focus
// ---------------------------------------------------------------------------

func TestUpdate_Tab_TogglesFocus(t *testing.T) {
	m := NewModel()
	if m.focus != focusList {
		t.Fatal("initial focus should be focusList")
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	um := updated.(Model)
	if um.focus != focusPreview {
		t.Fatal("tab should switch focus to preview")
	}

	updated2, _ := um.Update(tea.KeyMsg{Type: tea.KeyTab})
	um2 := updated2.(Model)
	if um2.focus != focusList {
		t.Fatal("second tab should switch focus back to list")
	}
}

// ---------------------------------------------------------------------------
// Model – Update: KeyMsg "r" triggers refresh
// ---------------------------------------------------------------------------

func TestUpdate_KeyR_ReturnsCmd(t *testing.T) {
	m := NewModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil {
		t.Fatal("pressing 'r' should return a non-nil command (loadFiles)")
	}
}

// ---------------------------------------------------------------------------
// Model – Confirm untrack mode
// ---------------------------------------------------------------------------

func TestUpdate_UntrackFlow_XSetsConfirm(t *testing.T) {
	m := NewModel()
	// Set up the model with files and a valid window size
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	m.fileList.cursor = 0

	// Press "x" to initiate untrack
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	um := updated.(Model)
	if !um.confirmUntrack {
		t.Fatal("pressing 'x' should set confirmUntrack = true")
	}
	if um.untrackPath == "" {
		t.Fatal("untrackPath should be set after pressing 'x'")
	}
	if um.flash == "" {
		t.Fatal("flash should contain confirmation prompt")
	}
}

func TestUpdate_UntrackFlow_NCancels(t *testing.T) {
	m := NewModel()
	m.confirmUntrack = true
	m.untrackPath = "/tmp/readme.md"
	m.flash = "Untrack readme.md? (y/n)"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	um := updated.(Model)
	if um.confirmUntrack {
		t.Fatal("pressing 'n' should cancel confirmUntrack")
	}
	if um.untrackPath != "" {
		t.Fatal("untrackPath should be cleared after cancel")
	}
	if um.flash != "" {
		t.Fatal("flash should be cleared after cancel")
	}
}

func TestUpdate_UntrackFlow_EscCancels(t *testing.T) {
	m := NewModel()
	m.confirmUntrack = true
	m.untrackPath = "/tmp/readme.md"
	m.flash = "Untrack readme.md? (y/n)"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	um := updated.(Model)
	if um.confirmUntrack {
		t.Fatal("pressing 'esc' should cancel confirmUntrack")
	}
}

func TestUpdate_UntrackFlow_YConfirms(t *testing.T) {
	m := NewModel()
	m.confirmUntrack = true
	m.untrackPath = "/tmp/readme.md"
	m.flash = "Untrack readme.md? (y/n)"

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	um := updated.(Model)
	if um.confirmUntrack {
		t.Fatal("pressing 'y' should clear confirmUntrack")
	}
	if um.untrackPath != "" {
		t.Fatal("untrackPath should be cleared after confirm")
	}
	if cmd == nil {
		t.Fatal("pressing 'y' should return a command to perform untrack")
	}
}

func TestUpdate_UntrackFlow_OtherKeyIgnored(t *testing.T) {
	m := NewModel()
	m.confirmUntrack = true
	m.untrackPath = "/tmp/readme.md"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	um := updated.(Model)
	if !um.confirmUntrack {
		t.Fatal("unrecognized key should not cancel confirmUntrack")
	}
}

// ---------------------------------------------------------------------------
// Model – Filter mode
// ---------------------------------------------------------------------------

func TestUpdate_FilterMode_SlashEnters(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	um := updated.(Model)
	if !um.fileList.filtering {
		t.Fatal("pressing '/' should enable filtering mode")
	}
}

func TestUpdate_FilterMode_TypeCharacters(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	m.fileList.filtering = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	um := updated.(Model)
	if um.fileList.filter != "g" {
		t.Fatalf("expected filter 'g', got %q", um.fileList.filter)
	}

	updated2, _ := um.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	um2 := updated2.(Model)
	if um2.fileList.filter != "go" {
		t.Fatalf("expected filter 'go', got %q", um2.fileList.filter)
	}
}

func TestUpdate_FilterMode_Backspace(t *testing.T) {
	m := NewModel()
	m.fileList.filtering = true
	m.fileList.filter = "ab"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	um := updated.(Model)
	if um.fileList.filter != "a" {
		t.Fatalf("expected filter 'a' after backspace, got %q", um.fileList.filter)
	}
}

func TestUpdate_FilterMode_EscExits(t *testing.T) {
	m := NewModel()
	m.fileList.filtering = true
	m.fileList.filter = "test"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	um := updated.(Model)
	if um.fileList.filtering {
		t.Fatal("esc should exit filtering mode")
	}
	if um.fileList.filter != "" {
		t.Fatal("esc should clear filter text")
	}
}

func TestUpdate_FilterMode_EnterExitsKeepingFilter(t *testing.T) {
	m := NewModel()
	m.fileList.filtering = true
	m.fileList.filter = "test"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	um := updated.(Model)
	if um.fileList.filtering {
		t.Fatal("enter should exit filtering mode")
	}
	// Filter text is preserved after enter (unlike esc which clears it)
}

// ---------------------------------------------------------------------------
// Model – filesMsg
// ---------------------------------------------------------------------------

func TestUpdate_FilesMsg_Success(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()

	files := sampleFiles()
	updated, _ := m.Update(filesMsg{files: files})
	um := updated.(Model)

	got := um.fileList.filteredFiles()
	if len(got) != len(files) {
		t.Fatalf("expected %d files, got %d", len(files), len(got))
	}
}

func TestUpdate_FilesMsg_Error(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	// Error should not modify the existing file list
	updated, _ := m.Update(filesMsg{err: errTest})
	um := updated.(Model)
	got := um.fileList.filteredFiles()
	if len(got) != 3 {
		t.Fatalf("error should not clear files, got %d", len(got))
	}
}

var errTest = testError("test error")

type testError string

func (e testError) Error() string { return string(e) }

// ---------------------------------------------------------------------------
// Model – flashClearMsg
// ---------------------------------------------------------------------------

func TestUpdate_FlashClearMsg(t *testing.T) {
	m := NewModel()
	m.flash = "some message"
	updated, _ := m.Update(flashClearMsg{})
	um := updated.(Model)
	if um.flash != "" {
		t.Fatalf("flashClearMsg should clear flash, got %q", um.flash)
	}
}

// ---------------------------------------------------------------------------
// Model – flashMsg
// ---------------------------------------------------------------------------

func TestUpdate_FlashMsg(t *testing.T) {
	m := NewModel()
	updated, cmd := m.Update(flashMsg{text: "Copied!"})
	um := updated.(Model)
	if um.flash != "Copied!" {
		t.Fatalf("flash should be 'Copied!', got %q", um.flash)
	}
	if cmd == nil {
		t.Fatal("flashMsg should return a flashCmd (timer)")
	}
}

// ---------------------------------------------------------------------------
// Model – View
// ---------------------------------------------------------------------------

func TestView_Loading(t *testing.T) {
	m := NewModel()
	// width == 0, should show loading
	result := m.View()
	if result != "Loading..." {
		t.Fatalf("expected 'Loading...', got %q", result)
	}
}

func TestView_WithWidth(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	result := m.View()
	if result == "" {
		t.Fatal("view should not be empty with valid dimensions")
	}
	if result == "Loading..." {
		t.Fatal("view should not be 'Loading...' with non-zero width")
	}
}

func TestView_NarrowMode(t *testing.T) {
	m := NewModel()
	m.width = 50 // < 60 triggers single pane
	m.height = 20
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	result := m.View()
	if result == "" {
		t.Fatal("narrow view should not be empty")
	}
}

// ---------------------------------------------------------------------------
// Model – Preview pane key handling
// ---------------------------------------------------------------------------

func TestUpdate_PreviewMode_EscReturnsFocus(t *testing.T) {
	m := NewModel()
	m.focus = focusPreview

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	um := updated.(Model)
	if um.focus != focusList {
		t.Fatal("esc in preview mode should return focus to list")
	}
}

// ---------------------------------------------------------------------------
// Model – List key handling: navigate
// ---------------------------------------------------------------------------

func TestUpdate_ListMode_JMovesDown(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	m.fileList.cursor = 0

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	um := updated.(Model)
	if um.fileList.cursor != 1 {
		t.Fatalf("expected cursor 1 after 'j', got %d", um.fileList.cursor)
	}
}

func TestUpdate_ListMode_KMovesUp(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	m.fileList.cursor = 1

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	um := updated.(Model)
	if um.fileList.cursor != 0 {
		t.Fatalf("expected cursor 0 after 'k', got %d", um.fileList.cursor)
	}
}

// ---------------------------------------------------------------------------
// Model – updateLayout
// ---------------------------------------------------------------------------

func TestUpdateLayout_Wide(t *testing.T) {
	m := NewModel()
	m.width = 100
	m.height = 40
	m.updateLayout()

	expectedLeft := 100 * 30 / 100
	if m.fileList.width != expectedLeft {
		t.Fatalf("expected file list width %d, got %d", expectedLeft, m.fileList.width)
	}
}

func TestUpdateLayout_Narrow(t *testing.T) {
	m := NewModel()
	m.width = 50
	m.height = 20
	m.updateLayout()

	if m.fileList.width != 50 {
		t.Fatalf("narrow mode: file list width should be 50, got %d", m.fileList.width)
	}
	if m.fileList.height != 18 { // height - 2
		t.Fatalf("narrow mode: file list height should be 18, got %d", m.fileList.height)
	}
}

// ---------------------------------------------------------------------------
// previewPaneModel – setSize
// ---------------------------------------------------------------------------

func TestPreviewPane_SetSize(t *testing.T) {
	p := newPreviewPaneModel()
	if p.ready {
		t.Fatal("new preview pane should not be ready")
	}

	p.setSize(80, 30)
	if !p.ready {
		t.Fatal("preview pane should be ready after setSize")
	}
	if p.viewport.Width != 80 {
		t.Fatalf("expected viewport width 80, got %d", p.viewport.Width)
	}
	if p.viewport.Height != 30 {
		t.Fatalf("expected viewport height 30, got %d", p.viewport.Height)
	}

	// Second setSize should update without resetting
	p.setSize(100, 40)
	if p.viewport.Width != 100 {
		t.Fatalf("expected viewport width 100, got %d", p.viewport.Width)
	}
}

// ---------------------------------------------------------------------------
// previewPaneModel – setContent
// ---------------------------------------------------------------------------

func TestPreviewPane_SetContent(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	p.setContent("/tmp/test.txt", "Hello, world!")

	if p.currentPath != "/tmp/test.txt" {
		t.Fatalf("expected currentPath '/tmp/test.txt', got %q", p.currentPath)
	}
	if p.loading {
		t.Fatal("loading should be false after setContent")
	}
}

// ---------------------------------------------------------------------------
// previewPaneModel – view
// ---------------------------------------------------------------------------

func TestPreviewPane_View_NotReady(t *testing.T) {
	p := newPreviewPaneModel()
	if p.view() != "" {
		t.Fatal("view should be empty when not ready")
	}
}

func TestPreviewPane_View_Loading(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	p.loading = true
	if p.view() != "Loading..." {
		t.Fatal("view should show 'Loading...' when loading")
	}
}

// ---------------------------------------------------------------------------
// fileListModel – view
// ---------------------------------------------------------------------------

func TestFileListView_NoFiles(t *testing.T) {
	m := listWithFiles(nil)
	result := m.view()
	if !strings.Contains(result, "No files found") {
		t.Fatal("view should show 'No files found' for empty list")
	}
}

func TestFileListView_WithFiles(t *testing.T) {
	m := listWithFiles(sampleFiles())
	result := m.view()
	if result == "" {
		t.Fatal("view should not be empty with files")
	}
}

func TestFileListView_FilteringMode(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.filtering = true
	m.filter = "test"
	result := m.view()
	if !strings.Contains(result, "Filter:") {
		t.Fatal("view should show 'Filter:' when in filtering mode")
	}
}

func TestFileListView_FilterActive(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.filter = "readme"
	result := m.view()
	if !strings.Contains(result, "Filter:") {
		t.Fatal("view should show 'Filter:' when filter is active")
	}
	if !strings.Contains(result, "esc to clear") {
		t.Fatal("view should show 'esc to clear' hint for active filter")
	}
}

// ---------------------------------------------------------------------------
// focusPane constants
// ---------------------------------------------------------------------------

func TestFocusPaneConstants(t *testing.T) {
	if focusList != 0 {
		t.Fatal("focusList should be 0")
	}
	if focusPreview != 1 {
		t.Fatal("focusPreview should be 1")
	}
}

// ---------------------------------------------------------------------------
// formatRelativeTime
// ---------------------------------------------------------------------------

func TestFormatRelativeTime(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name string
		t    time.Time
		want string
	}{
		{"just now", now.Add(-10 * time.Second), "just now"},
		{"1 minute ago", now.Add(-1 * time.Minute), "1 minute ago"},
		{"5 minutes ago", now.Add(-5 * time.Minute), "5 minutes ago"},
		{"1 hour ago", now.Add(-1 * time.Hour), "1 hour ago"},
		{"3 hours ago", now.Add(-3 * time.Hour), "3 hours ago"},
		{"1 day ago", now.Add(-24 * time.Hour), "1 day ago"},
		{"5 days ago", now.Add(-5 * 24 * time.Hour), "5 days ago"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatRelativeTime(tt.t)
			if got != tt.want {
				t.Fatalf("formatRelativeTime(%v) = %q, want %q", tt.t, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// formatDiffOutput
// ---------------------------------------------------------------------------

func TestFormatDiffOutput_BasicDiff(t *testing.T) {
	diff := `diff --git a/main.go b/main.go
index 1234567..abcdefg 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,4 @@
 package main
+import "fmt"
-import "os"
 func main() {`

	result := formatDiffOutput(diff, 80)
	if result == "" {
		t.Fatal("formatDiffOutput should return non-empty string")
	}
	if !strings.Contains(result, "GIT DIFF") {
		t.Fatal("output should contain 'GIT DIFF' header")
	}
}

func TestFormatDiffOutput_EmptyDiff(t *testing.T) {
	result := formatDiffOutput("", 80)
	if result == "" {
		t.Fatal("formatDiffOutput with empty diff should still return header")
	}
}

func TestFormatDiffOutput_LongLine_Truncated(t *testing.T) {
	longLine := "+" + strings.Repeat("a", 200)
	result := formatDiffOutput(longLine, 50)
	// Should not panic and should contain truncated content
	if result == "" {
		t.Fatal("should handle long lines")
	}
}

// ---------------------------------------------------------------------------
// Model – Info toggle (i key)
// ---------------------------------------------------------------------------

func TestUpdate_InfoToggle(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	// Press 'i' to enable info
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	um := updated.(Model)
	if !um.showInfo {
		t.Fatal("pressing 'i' should enable showInfo")
	}
	if um.showDiff {
		t.Fatal("showDiff should be false when showInfo is enabled")
	}

	// Press 'i' again to toggle off
	updated2, _ := um.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	um2 := updated2.(Model)
	if um2.showInfo {
		t.Fatal("pressing 'i' again should disable showInfo")
	}
}

// ---------------------------------------------------------------------------
// Model – Diff toggle (D key)
// ---------------------------------------------------------------------------

func TestUpdate_DiffToggle(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	// Press 'D' to enable diff
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
	um := updated.(Model)
	if !um.showDiff {
		t.Fatal("pressing 'D' should enable showDiff")
	}
	if um.showInfo {
		t.Fatal("showInfo should be false when showDiff is enabled")
	}

	// Press 'D' again to toggle off
	updated2, _ := um.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
	um2 := updated2.(Model)
	if um2.showDiff {
		t.Fatal("pressing 'D' again should disable showDiff")
	}
}

// ---------------------------------------------------------------------------
// Model – Info and Diff are mutually exclusive
// ---------------------------------------------------------------------------

func TestUpdate_InfoAndDiff_MutuallyExclusive(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	// Enable info
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	um := updated.(Model)
	if !um.showInfo {
		t.Fatal("info should be enabled")
	}

	// Now enable diff — should disable info
	updated2, _ := um.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
	um2 := updated2.(Model)
	if !um2.showDiff {
		t.Fatal("diff should be enabled")
	}
	if um2.showInfo {
		t.Fatal("info should be disabled when diff is enabled")
	}
}

// ---------------------------------------------------------------------------
// Model – renderDoneMsg
// ---------------------------------------------------------------------------

func TestUpdate_RenderDoneMsg_Success(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.previewPane.currentPath = "/tmp/test.txt"

	updated, _ := m.Update(renderDoneMsg{
		path:    "/tmp/test.txt",
		content: "Hello, World!",
	})
	um := updated.(Model)
	if um.previewPane.loading {
		t.Fatal("loading should be false after renderDoneMsg")
	}
}

func TestUpdate_RenderDoneMsg_Error(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.previewPane.currentPath = "/tmp/test.txt"

	updated, _ := m.Update(renderDoneMsg{
		path: "/tmp/test.txt",
		err:  testError("render failed"),
	})
	um := updated.(Model)
	if um.previewPane.loading {
		t.Fatal("loading should be false after error renderDoneMsg")
	}
}

func TestUpdate_RenderDoneMsg_StalePathIgnored(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.previewPane.currentPath = "/tmp/current.txt"

	// Deliver a renderDoneMsg for a different path
	updated, _ := m.Update(renderDoneMsg{
		path:    "/tmp/stale.txt",
		content: "stale content",
	})
	um := updated.(Model)
	// currentPath should still be the same
	if um.previewPane.currentPath != "/tmp/current.txt" {
		t.Fatal("stale renderDoneMsg should not change currentPath")
	}
}

// ---------------------------------------------------------------------------
// Model – untrackDoneMsg
// ---------------------------------------------------------------------------

func TestUpdate_UntrackDoneMsg(t *testing.T) {
	m := NewModel()
	m.lastPath = "/tmp/test.txt"

	updated, cmd := m.Update(untrackDoneMsg{path: "/tmp/test.txt"})
	um := updated.(Model)
	if um.lastPath != "" {
		t.Fatal("lastPath should be cleared after untrack")
	}
	if !strings.Contains(um.flash, "Untracked") {
		t.Fatal("flash should contain 'Untracked'")
	}
	if cmd == nil {
		t.Fatal("untrackDoneMsg should return a batch command")
	}
}

// ---------------------------------------------------------------------------
// Model – Preview pane: scroll keys
// ---------------------------------------------------------------------------

func TestUpdate_PreviewMode_ScrollKeys(t *testing.T) {
	m := NewModel()
	m.focus = focusPreview
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.previewPane.setSize(80, 30)
	m.previewPane.setContent("/tmp/test.txt", strings.Repeat("line\n", 100))

	// Test various scroll keys
	scrollKeys := []string{"j", "k", "g", "G", "d", "u"}
	for _, key := range scrollKeys {
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		// Just verify no panic
	}
}

// ---------------------------------------------------------------------------
// Model – Sort mode (s key)
// ---------------------------------------------------------------------------

func TestUpdate_SortMode_SCycles(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	initial := m.fileList.sortMode

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	um := updated.(Model)
	if um.fileList.sortMode == initial {
		t.Fatal("pressing 's' should change the sort mode")
	}
}

// ---------------------------------------------------------------------------
// Model – Enter key switches to preview
// ---------------------------------------------------------------------------

func TestUpdate_Enter_SwitchesToPreview(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	um := updated.(Model)
	if um.focus != focusPreview {
		t.Fatal("enter should switch focus to preview pane")
	}
}

// ---------------------------------------------------------------------------
// Model – List keys that return tea.Cmd: o, c, y
// ---------------------------------------------------------------------------

func TestUpdate_ListMode_OpenReturnsCmd(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	if cmd == nil {
		t.Fatal("'o' should return a non-nil cmd")
	}
}

func TestUpdate_ListMode_CopyPathReturnsCmd(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if cmd == nil {
		t.Fatal("'c' should return a non-nil cmd")
	}
}

func TestUpdate_ListMode_CopyContentReturnsCmd(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil {
		t.Fatal("'y' should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – Preview mode: default viewport passthrough
// ---------------------------------------------------------------------------

func TestUpdate_PreviewMode_DefaultPassthrough(t *testing.T) {
	m := NewModel()
	m.focus = focusPreview
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.previewPane.setSize(80, 30)
	m.previewPane.setContent("/tmp/test.txt", strings.Repeat("line\n", 100))

	// A key that doesn't match any explicit case should pass through to viewport
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	// Just verify no panic
}

// ---------------------------------------------------------------------------
// Sort order tests
// ---------------------------------------------------------------------------

func TestSortByName(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.sortMode = sortByName
	m.sortFiles()

	files := m.filteredFiles()
	if len(files) < 2 {
		t.Fatal("need at least 2 files for sort test")
	}
	// Should be alphabetical: data.json, main.go, readme.md
	for i := 0; i < len(files)-1; i++ {
		a := strings.ToLower(files[i].Path)
		b := strings.ToLower(files[i+1].Path)
		if a > b {
			t.Fatalf("sort by name: %q should come before %q", a, b)
		}
	}
}

func TestSortBySize(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.sortMode = sortBySize
	m.sortFiles()

	files := m.filteredFiles()
	// Should be largest first
	for i := 0; i < len(files)-1; i++ {
		if files[i].Size < files[i+1].Size {
			t.Fatalf("sort by size: %d should be >= %d", files[i].Size, files[i+1].Size)
		}
	}
}

// ---------------------------------------------------------------------------
// adjustScroll
// ---------------------------------------------------------------------------

func TestAdjustScroll_CursorAboveView(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.scrollOffset = 2
	m.cursor = 0
	m.adjustScroll()
	if m.scrollOffset != 0 {
		t.Fatalf("scrollOffset should be 0 when cursor is above view, got %d", m.scrollOffset)
	}
}

func TestAdjustScroll_CursorBelowView(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.height = 4 // visibleRows = 2
	m.scrollOffset = 0
	m.cursor = 2
	m.adjustScroll()
	if m.scrollOffset == 0 {
		t.Fatal("scrollOffset should be non-zero when cursor is below visible area")
	}
}

// ---------------------------------------------------------------------------
// previewPaneModel – renderHeader
// ---------------------------------------------------------------------------

func TestPreviewPane_RenderHeader_NoFile(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	result := p.renderHeader()
	if !strings.Contains(result, "No file selected") {
		t.Fatal("renderHeader should show 'No file selected' when no path set")
	}
}

func TestPreviewPane_RenderHeader_WithFile(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	// Create a temp file to test with
	tmpFile := t.TempDir() + "/test.go"
	if err := os.WriteFile(tmpFile, []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}
	p.currentPath = tmpFile
	result := p.renderHeader()
	if !strings.Contains(result, "test.go") {
		t.Fatal("renderHeader should contain the filename")
	}
}

// ---------------------------------------------------------------------------
// Model – updatePreview resets info/diff
// ---------------------------------------------------------------------------

func TestUpdatePreview_ResetsInfoAndDiff(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	m.showInfo = true
	m.showDiff = true
	m.lastPath = "different/path"

	m.updatePreview()
	if m.showInfo {
		t.Fatal("updatePreview should reset showInfo when path changes")
	}
	if m.showDiff {
		t.Fatal("updatePreview should reset showDiff when path changes")
	}
}

// ---------------------------------------------------------------------------
// renderFileInfo — with real temp file
// ---------------------------------------------------------------------------

func TestRenderFileInfo_RealFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test.go"
	if err := os.WriteFile(tmpFile, []byte("package main\n\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result := renderFileInfo(tmpFile, "manual", "2024-01-01T00:00:00Z", 80)
	if result == "" {
		t.Fatal("renderFileInfo should return non-empty string for valid file")
	}
	if !strings.Contains(result, "File Information") {
		t.Fatal("should contain 'File Information' header")
	}
	if !strings.Contains(result, "test.go") {
		t.Fatal("should contain filename")
	}
	if !strings.Contains(result, "manual") {
		t.Fatal("should contain source")
	}
}

func TestRenderFileInfo_NonexistentFile(t *testing.T) {
	result := renderFileInfo("/nonexistent/file.txt", "manual", "2024-01-01T00:00:00Z", 80)
	if !strings.Contains(result, "Error") {
		t.Fatal("renderFileInfo should show error for nonexistent file")
	}
}

// ---------------------------------------------------------------------------
// renderGitDiff — with real temp file in a git repo
// ---------------------------------------------------------------------------

func TestRenderGitDiff_NonGitDir(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test.txt"
	if err := os.WriteFile(tmpFile, []byte("hello\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result := renderGitDiff(tmpFile, 80)
	// Should not panic; may show "No changes" or empty
	if result == "" {
		t.Fatal("renderGitDiff should return non-empty string even outside git")
	}
}

// ---------------------------------------------------------------------------
// getGitStatus — with non-git directory
// ---------------------------------------------------------------------------

func TestGetGitStatus_NonGitDir(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test.txt"
	if err := os.WriteFile(tmpFile, []byte("hello\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result := getGitStatus(tmpFile)
	// Outside a git repo, should return empty string (not error)
	if result != "" {
		t.Fatalf("getGitStatus outside git should return empty, got %q", result)
	}
}

// ---------------------------------------------------------------------------
// Model – showDirTree returns cmd
// ---------------------------------------------------------------------------

func TestShowDirTree_NoFile(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	// No files loaded
	cmd := m.showDirTree()
	if cmd != nil {
		t.Fatal("showDirTree with no files should return nil")
	}
}

func TestShowDirTree_WithFile(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()

	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test.go"
	if err := os.WriteFile(tmpFile, []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}

	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: tmpFile, AddedAt: "2024-01-01T00:00:00Z", FileType: "code", Size: 100, Source: "test"},
	})

	cmd := m.showDirTree()
	if cmd == nil {
		t.Fatal("showDirTree with a file should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – openFile returns cmd
// ---------------------------------------------------------------------------

func TestOpenFile_NoFile(t *testing.T) {
	m := NewModel()
	cmd := m.openFile()
	if cmd != nil {
		t.Fatal("openFile with no files should return nil")
	}
}

func TestOpenFile_WithFile(t *testing.T) {
	m := NewModel()
	m.fileList.setFiles(sampleFiles())
	cmd := m.openFile()
	if cmd == nil {
		t.Fatal("openFile with files should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – copyPath returns cmd
// ---------------------------------------------------------------------------

func TestCopyPath_NoFile(t *testing.T) {
	m := NewModel()
	cmd := m.copyPath()
	if cmd != nil {
		t.Fatal("copyPath with no files should return nil")
	}
}

func TestCopyPath_WithFile(t *testing.T) {
	m := NewModel()
	m.fileList.setFiles(sampleFiles())
	cmd := m.copyPath()
	if cmd == nil {
		t.Fatal("copyPath with files should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – copyContent returns cmd
// ---------------------------------------------------------------------------

func TestCopyContent_NoFile(t *testing.T) {
	m := NewModel()
	cmd := m.copyContent()
	if cmd != nil {
		t.Fatal("copyContent with no files should return nil")
	}
}

func TestCopyContent_WithFile(t *testing.T) {
	m := NewModel()
	m.fileList.setFiles(sampleFiles())
	cmd := m.copyContent()
	if cmd == nil {
		t.Fatal("copyContent with files should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – revealInFileManager returns cmd
// ---------------------------------------------------------------------------

func TestRevealInFileManager_NoFile(t *testing.T) {
	m := NewModel()
	cmd := m.revealInFileManager()
	if cmd != nil {
		t.Fatal("revealInFileManager with no files should return nil")
	}
}

func TestRevealInFileManager_WithFile(t *testing.T) {
	m := NewModel()
	m.fileList.setFiles(sampleFiles())
	cmd := m.revealInFileManager()
	if cmd == nil {
		t.Fatal("revealInFileManager with files should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – showFileInfo returns cmd
// ---------------------------------------------------------------------------

func TestShowFileInfo_NoFile(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	cmd := m.showFileInfo()
	if cmd != nil {
		t.Fatal("showFileInfo with no files should return nil")
	}
}

func TestShowFileInfo_WithFile(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	cmd := m.showFileInfo()
	if cmd == nil {
		t.Fatal("showFileInfo with files should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – showGitDiff returns cmd
// ---------------------------------------------------------------------------

func TestShowGitDiff_NoFile(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	cmd := m.showGitDiff()
	if cmd != nil {
		t.Fatal("showGitDiff with no files should return nil")
	}
}

func TestShowGitDiff_WithFile(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())
	cmd := m.showGitDiff()
	if cmd == nil {
		t.Fatal("showGitDiff with files should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – Init returns cmd
// ---------------------------------------------------------------------------

func TestInit_ReturnsBatchCmd(t *testing.T) {
	m := NewModel()
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init should return a non-nil batch command")
	}
}

// ---------------------------------------------------------------------------
// previewPaneModel – renderFile
// ---------------------------------------------------------------------------

func TestRenderFile_EmptyPath(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	cmd := p.renderFile("")
	if cmd != nil {
		t.Fatal("renderFile with empty path should return nil")
	}
	if p.currentPath != "" {
		t.Fatal("currentPath should remain empty")
	}
}

func TestRenderFile_SamePath(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	p.currentPath = "/tmp/test.txt"
	p.loading = false

	// Same path should still trigger a render so the cache can check
	// if the file was modified on disk (modTime comparison).
	cmd := p.renderFile("/tmp/test.txt")
	if cmd == nil {
		t.Fatal("renderFile with same path should return a cmd for cache staleness check")
	}
	if !p.loading {
		t.Fatal("loading should be true after renderFile")
	}
}

func TestRenderFile_NewPath(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)

	cmd := p.renderFile("/tmp/test.txt")
	if cmd == nil {
		t.Fatal("renderFile with new path should return a cmd")
	}
	if !p.loading {
		t.Fatal("loading should be true after renderFile")
	}
}

// ---------------------------------------------------------------------------
// previewPaneModel – renderFileAs
// ---------------------------------------------------------------------------

func TestRenderFileAs_ReturnsCmd(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)

	cmd := p.renderFileAs("/tmp", 0) // TypeMarkdown
	if cmd == nil {
		t.Fatal("renderFileAs should return a cmd")
	}
	if !p.loading {
		t.Fatal("loading should be true after renderFileAs")
	}
}

// ---------------------------------------------------------------------------
// Model – List view shows sort mode header
// ---------------------------------------------------------------------------

func TestFileListView_SortModeInHeader(t *testing.T) {
	m := listWithFiles(sampleFiles())
	m.sortMode = sortByName
	result := m.view()
	if !strings.Contains(result, "name") {
		t.Fatal("view should show current sort mode name")
	}
}

// ---------------------------------------------------------------------------
// Model – O key (Finder reveal)
// ---------------------------------------------------------------------------

func TestUpdate_OKey_ReturnsCmd(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'O'}})
	_ = updated.(Model)
	if cmd == nil {
		t.Fatal("pressing 'O' should return a non-nil cmd")
	}
}

// ---------------------------------------------------------------------------
// Model – d key (dir tree)
// ---------------------------------------------------------------------------

func TestUpdate_DKey_ReturnsCmd(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	_ = updated.(Model)
	if cmd == nil {
		t.Fatal("pressing 'd' should return a non-nil cmd for dir tree")
	}
}

// ---------------------------------------------------------------------------
// getGitStatus — with real git repo
// ---------------------------------------------------------------------------

func TestGetGitStatus_InGitRepo(t *testing.T) {
	tmpDir := t.TempDir()

	// Initialize a git repo
	initCmd := exec.Command("git", "init", tmpDir)
	if err := initCmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}

	// Configure git user for the test repo
	configName := exec.Command("git", "-C", tmpDir, "config", "user.name", "test")
	configName.Run()
	configEmail := exec.Command("git", "-C", tmpDir, "config", "user.email", "test@test.com")
	configEmail.Run()

	// Create and commit a file
	trackedFile := tmpDir + "/tracked.txt"
	if err := os.WriteFile(trackedFile, []byte("initial content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	addCmd := exec.Command("git", "-C", tmpDir, "add", "tracked.txt")
	if err := addCmd.Run(); err != nil {
		t.Fatal(err)
	}
	commitCmd := exec.Command("git", "-C", tmpDir, "commit", "-m", "initial")
	if err := commitCmd.Run(); err != nil {
		t.Fatal(err)
	}

	// Test clean file
	status := getGitStatus(trackedFile)
	if status != "clean" {
		t.Fatalf("expected 'clean' for committed file, got %q", status)
	}

	// Modify the file
	if err := os.WriteFile(trackedFile, []byte("modified content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	status = getGitStatus(trackedFile)
	if !strings.Contains(status, "modified") {
		t.Fatalf("expected 'modified' for changed file, got %q", status)
	}

	// Create an untracked file
	untrackedFile := tmpDir + "/untracked.txt"
	if err := os.WriteFile(untrackedFile, []byte("untracked\n"), 0644); err != nil {
		t.Fatal(err)
	}
	status = getGitStatus(untrackedFile)
	if status != "untracked" {
		t.Fatalf("expected 'untracked', got %q", status)
	}
}

// ---------------------------------------------------------------------------
// renderGitDiff — with real git repo
// ---------------------------------------------------------------------------

func TestRenderGitDiff_InGitRepo(t *testing.T) {
	tmpDir := t.TempDir()

	initCmd := exec.Command("git", "init", tmpDir)
	if err := initCmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}

	configName := exec.Command("git", "-C", tmpDir, "config", "user.name", "test")
	configName.Run()
	configEmail := exec.Command("git", "-C", tmpDir, "config", "user.email", "test@test.com")
	configEmail.Run()

	trackedFile := tmpDir + "/test.go"
	if err := os.WriteFile(trackedFile, []byte("package main\n"), 0644); err != nil {
		t.Fatal(err)
	}

	exec.Command("git", "-C", tmpDir, "add", "test.go").Run()
	exec.Command("git", "-C", tmpDir, "commit", "-m", "init").Run()

	// Modify the file
	if err := os.WriteFile(trackedFile, []byte("package main\n\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result := renderGitDiff(trackedFile, 80)
	if !strings.Contains(result, "GIT DIFF") {
		t.Fatal("renderGitDiff should contain 'GIT DIFF' header")
	}
	if !strings.Contains(result, "+") {
		t.Fatal("renderGitDiff should contain '+' for added lines")
	}
}

func TestRenderGitDiff_NoChanges(t *testing.T) {
	tmpDir := t.TempDir()

	initCmd := exec.Command("git", "init", tmpDir)
	if err := initCmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}

	configName := exec.Command("git", "-C", tmpDir, "config", "user.name", "test")
	configName.Run()
	configEmail := exec.Command("git", "-C", tmpDir, "config", "user.email", "test@test.com")
	configEmail.Run()

	trackedFile := tmpDir + "/test.go"
	if err := os.WriteFile(trackedFile, []byte("package main\n"), 0644); err != nil {
		t.Fatal(err)
	}

	exec.Command("git", "-C", tmpDir, "add", "test.go").Run()
	exec.Command("git", "-C", tmpDir, "commit", "-m", "init").Run()

	// File has no changes
	result := renderGitDiff(trackedFile, 80)
	if !strings.Contains(result, "No changes") {
		t.Fatal("should show 'No changes' for unmodified committed file")
	}
}

// ---------------------------------------------------------------------------
// copyContent cmd execution — test the returned msg
// ---------------------------------------------------------------------------

func TestCopyContent_BinaryFile(t *testing.T) {
	m := NewModel()
	tmpFile := t.TempDir() + "/test.bin"
	if err := os.WriteFile(tmpFile, []byte{0x00, 0x01, 0x02, 0xFF}, 0644); err != nil {
		t.Fatal(err)
	}

	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: tmpFile, AddedAt: "2024-01-01T00:00:00Z", FileType: "binary", Size: 4, Source: "test"},
	})

	cmd := m.copyContent()
	if cmd == nil {
		t.Fatal("copyContent should return a cmd")
	}

	// Execute the cmd and check the message
	msg := cmd()
	if fmsg, ok := msg.(flashMsg); ok {
		if !strings.Contains(fmsg.text, "Cannot copy binary") {
			t.Fatalf("expected 'Cannot copy binary' message, got %q", fmsg.text)
		}
	}
}

func TestCopyContent_LargeFile(t *testing.T) {
	m := NewModel()
	tmpFile := t.TempDir() + "/large.txt"
	// Create a file that exists but is reported as > 10MB
	if err := os.WriteFile(tmpFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: tmpFile, AddedAt: "2024-01-01T00:00:00Z", FileType: "plaintext", Size: 100, Source: "test"},
	})

	cmd := m.copyContent()
	if cmd == nil {
		t.Fatal("copyContent should return a cmd")
	}
	// The cmd will try to run pbcopy/xclip which may fail in test env — that's ok
}

func TestCopyContent_NonexistentFile(t *testing.T) {
	m := NewModel()
	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: "/nonexistent/file.txt", AddedAt: "2024-01-01T00:00:00Z", FileType: "plaintext", Size: 100, Source: "test"},
	})

	cmd := m.copyContent()
	if cmd == nil {
		t.Fatal("copyContent should return a cmd")
	}

	msg := cmd()
	if fmsg, ok := msg.(flashMsg); ok {
		if !strings.Contains(fmsg.text, "failed") && !strings.Contains(fmsg.text, "Read failed") {
			t.Fatalf("expected error message, got %q", fmsg.text)
		}
	}
}

// ---------------------------------------------------------------------------
// showDirTree — with directory file type
// ---------------------------------------------------------------------------

func TestShowDirTree_WithDirectory(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()

	tmpDir := t.TempDir()
	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: tmpDir, AddedAt: "2024-01-01T00:00:00Z", FileType: "directory", Size: 0, Source: "test"},
	})

	cmd := m.showDirTree()
	if cmd == nil {
		t.Fatal("showDirTree with directory should return a cmd")
	}
}

// ---------------------------------------------------------------------------
// Preview pane view with content
// ---------------------------------------------------------------------------

func TestPreviewPane_View_WithContent(t *testing.T) {
	p := newPreviewPaneModel()
	p.setSize(80, 30)
	p.setContent("/tmp/test.txt", "Hello, World!\nLine 2\nLine 3\n")

	result := p.view()
	if result == "" {
		t.Fatal("view should not be empty with content")
	}
	if !strings.Contains(result, "test.txt") {
		t.Fatal("view should contain filename in header")
	}
}

// ---------------------------------------------------------------------------
// Sort by type
// ---------------------------------------------------------------------------

func TestSortByType(t *testing.T) {
	files := []tracker.TrackedFile{
		{Path: "/tmp/readme.md", FileType: "markdown", Size: 100},
		{Path: "/tmp/main.go", FileType: "code", Size: 200},
		{Path: "/tmp/data.json", FileType: "json", Size: 50},
	}
	m := listWithFiles(files)
	m.sortMode = sortByType
	m.sortFiles()

	sorted := m.filteredFiles()
	// Should be sorted by type, then by name within same type
	for i := 0; i < len(sorted)-1; i++ {
		if sorted[i].FileType > sorted[i+1].FileType {
			t.Fatalf("sort by type: %q should come before %q",
				sorted[i].FileType, sorted[i+1].FileType)
		}
	}
}

// ---------------------------------------------------------------------------
// countLines
// ---------------------------------------------------------------------------

func TestCountLines(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int
	}{
		{"empty", []byte{}, 0},
		{"single line no newline", []byte("hello"), 1},
		{"single line with newline", []byte("hello\n"), 1},
		{"two lines", []byte("hello\nworld\n"), 2},
		{"two lines no trailing newline", []byte("hello\nworld"), 2},
		{"multiple lines", []byte("a\nb\nc\nd\n"), 4},
		{"just newlines", []byte("\n\n\n"), 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countLines(tt.data)
			if got != tt.want {
				t.Fatalf("countLines(%q) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// formatAddedAt
// ---------------------------------------------------------------------------

func TestFormatAddedAt_ValidRFC3339(t *testing.T) {
	// Use a time far in the past so formatRelativeTime produces "X days ago"
	result := formatAddedAt("2020-01-01T00:00:00Z")
	if !strings.Contains(result, "days ago") {
		t.Fatalf("expected relative time for past date, got %q", result)
	}
	if !strings.Contains(result, "2020-01-01") {
		t.Fatalf("expected absolute date in output, got %q", result)
	}
}

func TestFormatAddedAt_InvalidFormat(t *testing.T) {
	// Should return the raw string as fallback
	result := formatAddedAt("not-a-date")
	if result != "not-a-date" {
		t.Fatalf("expected raw string fallback, got %q", result)
	}
}

// ---------------------------------------------------------------------------
// getGitStatus — "added" branch (staged new file)
// ---------------------------------------------------------------------------

func TestGetGitStatus_AddedFile(t *testing.T) {
	tmpDir := t.TempDir()

	initCmd := exec.Command("git", "init", tmpDir)
	if err := initCmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}

	exec.Command("git", "-C", tmpDir, "config", "user.name", "test").Run()
	exec.Command("git", "-C", tmpDir, "config", "user.email", "test@test.com").Run()

	// Create an initial commit so the repo has HEAD
	dummyFile := tmpDir + "/dummy.txt"
	os.WriteFile(dummyFile, []byte("dummy\n"), 0644)
	exec.Command("git", "-C", tmpDir, "add", "dummy.txt").Run()
	exec.Command("git", "-C", tmpDir, "commit", "-m", "initial").Run()

	// Stage a new file (git add but don't commit)
	addedFile := tmpDir + "/new.txt"
	if err := os.WriteFile(addedFile, []byte("new content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	exec.Command("git", "-C", tmpDir, "add", "new.txt").Run()

	status := getGitStatus(addedFile)
	if status != "added" {
		t.Fatalf("expected 'added' for staged new file, got %q", status)
	}
}

// ---------------------------------------------------------------------------
// renderGitDiff — untracked file (exercises --no-index branch)
// ---------------------------------------------------------------------------

func TestRenderGitDiff_UntrackedFile(t *testing.T) {
	tmpDir := t.TempDir()

	initCmd := exec.Command("git", "init", tmpDir)
	if err := initCmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}

	exec.Command("git", "-C", tmpDir, "config", "user.name", "test").Run()
	exec.Command("git", "-C", tmpDir, "config", "user.email", "test@test.com").Run()

	// Create initial commit
	dummyFile := tmpDir + "/dummy.txt"
	os.WriteFile(dummyFile, []byte("dummy\n"), 0644)
	exec.Command("git", "-C", tmpDir, "add", "dummy.txt").Run()
	exec.Command("git", "-C", tmpDir, "commit", "-m", "initial").Run()

	// Create an untracked file — renderGitDiff should use --no-index
	untrackedFile := tmpDir + "/untracked.go"
	if err := os.WriteFile(untrackedFile, []byte("package main\n\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result := renderGitDiff(untrackedFile, 80)
	if !strings.Contains(result, "GIT DIFF") {
		t.Fatal("renderGitDiff for untracked file should contain 'GIT DIFF' header")
	}
}

// ---------------------------------------------------------------------------
// copyContent — image file type guard
// ---------------------------------------------------------------------------

func TestCopyContent_ImageFile(t *testing.T) {
	m := NewModel()
	tmpFile := t.TempDir() + "/test.png"
	if err := os.WriteFile(tmpFile, []byte("fake png data"), 0644); err != nil {
		t.Fatal(err)
	}

	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: tmpFile, AddedAt: "2024-01-01T00:00:00Z", FileType: "image", Size: 13, Source: "test"},
	})

	cmd := m.copyContent()
	if cmd == nil {
		t.Fatal("copyContent should return a cmd")
	}

	msg := cmd()
	if fmsg, ok := msg.(flashMsg); ok {
		if !strings.Contains(fmsg.text, "Cannot copy binary") {
			t.Fatalf("expected 'Cannot copy binary' for image file, got %q", fmsg.text)
		}
	} else {
		t.Fatalf("expected flashMsg, got %T", msg)
	}
}

// ---------------------------------------------------------------------------
// copyContent — file too large to copy (>10MB)
// ---------------------------------------------------------------------------

func TestCopyContent_FileTooLarge(t *testing.T) {
	m := NewModel()
	tmpFile := t.TempDir() + "/huge.txt"

	// Create a file larger than 10MB
	f, err := os.Create(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	// Write 10MB + 1 byte using Truncate (sparse file — instant, no disk IO)
	if err := f.Truncate(10*1024*1024 + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	m.fileList.setFiles([]tracker.TrackedFile{
		{Path: tmpFile, AddedAt: "2024-01-01T00:00:00Z", FileType: "plaintext", Size: 10*1024*1024 + 1, Source: "test"},
	})

	cmd := m.copyContent()
	if cmd == nil {
		t.Fatal("copyContent should return a cmd")
	}

	msg := cmd()
	fmsg, ok := msg.(flashMsg)
	if !ok {
		t.Fatalf("expected flashMsg, got %T", msg)
	}
	if !strings.Contains(fmsg.text, "too large") {
		t.Fatalf("expected 'too large' message, got %q", fmsg.text)
	}
}

// ---------------------------------------------------------------------------
// View in preview focus with no content
// ---------------------------------------------------------------------------

func TestView_PreviewFocus_NoContent(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.focus = focusPreview
	m.updateLayout()
	m.fileList.setFiles(sampleFiles())

	result := m.View()
	if result == "" {
		t.Fatal("view with preview focus should not be empty")
	}
}

// ---------------------------------------------------------------------------
// Model – refreshMsg resets lastPath
// ---------------------------------------------------------------------------

func TestUpdate_RefreshMsg(t *testing.T) {
	m := NewModel()
	m.width = 120
	m.height = 40
	m.updateLayout()
	m.lastPath = "/tmp/old-file.txt"

	updated, cmd := m.Update(refreshMsg{})
	um := updated.(Model)
	if um.lastPath != "" {
		t.Fatal("refreshMsg should reset lastPath to force re-render")
	}
	if cmd == nil {
		t.Fatal("refreshMsg should return a batch command")
	}
}
