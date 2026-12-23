package settings

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (f form) font(name, desc string) field {
	return field{name, desc, func() {
		value := signal(f.values, name, "系统默认")
		fonts := FontOptions{Label: locale.Text(name), Default: "系统默认", Current: value.Get, Monospaced: name == "codeFont"}
		ui.Select(value, nil, fonts.selectProps()).Style(settingSelectSize())
	}, true}
}

func (f form) interfaceOptions() {
	look := field{"appearance", "", f.Appearance, true}
	if look.draw == nil {
		look = f.choice("appearance", "", 0, locale.System(), locale.Light(), locale.Dark())
	}
	f.group("", look, choice("motion", locale.MotionHint(), f.Motion, locale.Reduced(), locale.Full()),
		f.choice("emojiStyle", locale.FluentUsesTheSameCommonEmojiOnMacOS(), 0, "Fluent", locale.SystemStyle()),
		toggle("windowBackground", locale.WindowBackgroundHint(), f.Opaque))
}
func (f form) appearance() {
	f.interfaceOptions()
	rows := []field{f.font("interfaceFont", locale.InterfaceFontHint()), f.choice("interfaceSize", "", 1, locale.Small(), locale.Standard(), locale.Large())}
	if f.InterfaceStyle != nil {
		rows = append(rows, field{"interfaceStyle", "", f.InterfaceStyle, true})
	}
	f.group(locale.InterfaceLabel(), rows...)
	f.document()
}
func (f form) document() {
	docs := []field{f.font("documentFont", locale.DocumentFontHint()), f.font("codeFont", locale.CodeFontHint()), f.font("fallbackFont", locale.FallbackFontHint()),
		f.metric("textSize", "", f.BodySize, 16, 10, 40, locale.Small(), locale.Standard(), locale.Large(), locale.ExtraLarge()),
		f.metric("lineSpacing", locale.SpaceBetweenLinesOfBodyTextInEvery(), f.LineHeight, 155, 100, 250, locale.Compact(), locale.Standard(), locale.Relaxed()),
		f.metric("paragraphSpacing", locale.ParagraphGapHint(), f.Spacing, 8, 0, 40, locale.Compact(), locale.Standard(), locale.Relaxed()),
		f.toggle("firstLineIndent", locale.IndentTheFirstLineOfBodyParagraphsBy(), false),
		choice("defaultPageWidth", locale.PageWidthHint(), f.Width, locale.Standard(), locale.Wide(), locale.FullWidth()),
		choice("title", locale.TitleHint(), f.Title, locale.Standard(), locale.Small(), locale.Hide()),
		f.toggle("documentInfo", locale.ShowsWhenANoteWasCreatedAndLast(), false),
		f.toggle("documentProperties", locale.PropertiesHint(), true),
		choice("outline", locale.ShowsTheHeadingsBesideTheText(), f.Outline, locale.Left(), locale.Right(), locale.Close()),
		f.selectOne("documentTheme", "", "飞书", "Craft", "Notion", "Obsidian")}
	if f.CodeStyle != nil {
		docs = append(docs, field{"codeBlockStyle", "", f.CodeStyle, true})
	}
	f.group(locale.Document(), docs...)
	if f.RowsOnly {
		return
	}
	ui.Card(func() {
		mygo.Text(locale.MorningInTheMountains()).Style(s.FontSize(24), s.FontWeight(600))
		mygo.Text(locale.MistLiftsFromTheLakeBeyondThePines()).Style(s.FontSize(func() float32 { return f.TextSize() }), s.LineHeight(func() float32 { return f.Leading() }))
	}).Style(s.Width(s.Fill), s.Padding(24), s.Gap(12))
}
func (st *State) TextSize() float32 {
	return []float32{14, 16, 18, 20, float32(signal(st.choices, "custom.textSize", 16).Get())}[min(4, max(0, st.BodySize.Get()))]
}
func (st *State) Leading() float32 {
	return []float32{1.4, 1.625, 1.8, float32(signal(st.choices, "custom.lineSpacing", 155).Get()) / 100}[min(3, max(0, st.LineHeight.Get()))]
}
func (st *State) ParagraphGap() float32 {
	return []float32{4, 8, 12, float32(signal(st.choices, "custom.paragraphSpacing", 8).Get())}[min(3, max(0, st.Spacing.Get()))]
}

func stepper(name string, value *mygo.Signal[int], low, high int) {
	mygo.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.IconButton("minus", locale.Decrease()+" "+locale.Text(name)).OnClick(func() { value.Set(max(low, value.Peek()-1)) })
		mygo.Text(func() string { return fmt.Sprint(value.Get()) }).Style(s.MinWidth(22), s.TextAlign(s.Center))
		ui.IconButton("plus", locale.Increase()+" "+locale.Text(name)).OnClick(func() { value.Set(min(high, value.Peek()+1)) })
	})
}
func (f form) metric(title, desc string, index *mygo.Signal[int], start, low, high int, labels ...string) field {
	r := choice(title, desc, index, append(labels, locale.Custom())...)
	part := r.draw
	r.draw = func() {
		mygo.Column().Style(s.Gap(6), s.Align(s.End)).Children(func() {
			part()
			mygo.Show(func() bool { return index.Get() == len(labels) }, func() { stepper(title, signal(f.choices, "custom."+title, start), low, high) })
		})
	}
	return r
}

func (f form) editing() {
	f.group("", f.toggle("backspaceReturnsToTitle", locale.BackspaceAtTheStartOfTheBodyMoves(), true),
		f.toggle("spaceBetweenChineseAndEnglish", locale.CjkSpacingHint(), false),
		f.toggle("markdownShortcuts", locale.TypeOrFollowedBySpaceForHeadingsLists(), true),
		f.toggle("autoPairBracketsAndQuotes", locale.AutoPairHint(), true),
		f.toggle("smartPunctuation", locale.StraightQuotesBecomeCurlyOnesAnEmDash(), false),
		f.toggle("workOutSums", locale.TypeAfterACalculationToSeeTheResult(), true),
		f.choice("insertMenuStyle", locale.ShowAListOrAGridOfCategories(), 0, locale.List(), locale.Tiles()),
		f.toggle("vimMode", locale.UseVimNormalInsertAndVisualModesEsc(), false),
		f.toggle("switchInputMethodAutomatically", locale.AutoIMEHint(), false))
	f.group(locale.NewItem(), f.selectOne("quickNewN", "createTypeHint", "lastUsed", "document", "markdown"))
	f.group(locale.QuickNotes(), f.selectOne("quickNotesGoTo", "notesFromNewNoteWindowAndTheGlobal", "myDocuments", "fieldNotes", "addFolder"),
		f.input("subfolder", locale.FolderPatternHint(), "YYYY/MM"),
		f.input("nameFormat", locale.UseYYYYMMDDHHMmAndSs(), "YYYYMMDD"),
		f.toggle("removeEmptyNotesOnClose", locale.AQuickNoteClosedWithNothingWrittenIn(), true))
	f.group(locale.CodeBlockType(), f.toggle("wrapCodeBlocks", locale.WrapLongLinesInNewAndPastedCode(), true), f.selectOne("codeIndent", "whatTabPutsInACodeBlock", "label4Spaces", "label2Spaces", "tab"))
	f.group(locale.Paste(), f.choice("pastingFromOtherApps", locale.KeepHeadingsListsAndBoldTextWhenPasting(), 0, locale.KeepFormatting(), locale.TextOnly()))
	f.group(locale.PrintingAndPDF(), f.toggle("pageNumbers", locale.PageNumberHint(), true))
	f.group(locale.FocusedWriting(), f.toggle("smoothCaret", locale.SmoothCaretHint(), true), f.toggle("typewriterMode", locale.TheLineYouReTypingStaysInThe(), false), f.toggle("paragraphFocus", locale.TheParagraphYouReWritingStaysClearThe(), false))
	f.group(locale.Image(), f.toggle("uploadImagesAutomatically", locale.ImagesStayLocalByDefaultTurnOnTo(), false),
		f.input("uploadURL", locale.LoopbackOnlyLeaveBlankForTheDefault(), "http://127.0.0.1:36677/upload"), f.action("checkConnection", locale.CheckConnectionHint(), locale.CheckConnection()),
		f.selectOne("widthOfNewPictures", "imageWidthHint", "originalSize", "label25OfThePage", "label50OfThePage", "label75OfThePage", "label100OfThePage"),
		f.choice("alignmentOfNewPictures", locale.YouCanAlsoChangeAlignmentOnTheImage(), 0, locale.Center(), locale.AlignImageStart()), f.choice("wherePicturesAreKept", locale.StoreNewImagesAndAttachmentsNextToThe(), 0, locale.WithTheDocument(), locale.TopLevelFolder()))
	f.group(locale.Comment(), f.choice("commentsPanel", locale.InOnDemandModeClickCommentsInThe(), 0, locale.Always(), locale.WhenNeeded()))
	f.group(locale.VersionHistory(), f.toggle("keepVersionsOnThisComputer", locale.EachDocumentSEarlierVersionsAreKeptIn(), true),
		field{"versionsKept", locale.SnapshotsKeptForEachDocument130(), func() { stepper("versionsKept", signal(f.choices, "versionsKept", 10), 1, 30) }, false},
		f.action("clearVersionsOnThisComputer", locale.ClearHistoryHint(), locale.Clear()))
	f.group(locale.SpellingAndGrammar(), f.toggle("checkSpellingWhileTyping", locale.SpellCheckHint(), false), f.toggle("checkGrammar", locale.GrammarIssuesGetAGreenWavyUnderlineRight(), false),
		f.selectOne("language", "spellLanguageHint", "detectLanguage", "English", "Deutsch", "Français", "Español"), f.input("customDictionary", locale.WordsYouAddWillNoLongerBeFlagged(), locale.AddAWord()))
}
func (f form) privacy() {
	f.group("", f.toggle("downloadWebImages", locale.WhenOffTheAppStaysOfflineWebImages(), true),
		f.toggle("checkForUpdatesAutomatically", locale.UpdatesHint(), true),
		f.toggle("anonymousUsageStatistics", locale.UsageNote(), false),
		f.toggle("sendCrashReports", locale.AfterQuietQuitsOnAnErrorItSends(), false))
	f.group("", f.input("proxy", locale.EmptyFollowsTheSystemProxyCanTConnect(), locale.System()))
}
