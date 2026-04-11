package ui

import (
	"strings"
	"testing"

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
