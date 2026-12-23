package settings

import (
	_ "embed"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

//go:embed quiet.png
var appIcon []byte

func (f form) about() {
	mygo.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.PaddingTop(24)).Children(func() {
		if img, err := mygo.DecodeBitmap(appIcon); err == nil {
			mygo.Image(img).Style(s.Width(88), s.Height(88))
		}
		mygo.Text("Quiet").Style(s.FontSize(24), s.FontWeight(600))
		mygo.Text(locale.Version0216()).Style(s.TextColor(s.Palette.TextMuted))
		mygo.Text(locale.AboutSummary())
	})
	f.group("", f.action("softwareUpdate", locale.QuietIsUpToDate(), locale.CheckNow()))
	f.group("", f.action("gettingStarted", locale.PutsThisVersionSGuideInANew(), locale.ReImport()))
	f.group("", f.action("website", "https://quiet.md", locale.Open()), f.action("projectPage", "https://github.com/s1dashu/quiet-md", locale.Open()))
}
func (f form) changelog() {
	for _, rel := range releases {
		ui.Card(func() {
			mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				mygo.Text(rel.version).Style(s.FontSize(18), s.FontWeight(600))
				mygo.Text(rel.date).Style(s.TextColor(s.Palette.TextMuted))
				if rel.version == releases[0].version {
					ui.Badge(locale.Current())
				}
			})
			for _, change := range rel.changes {
				mygo.Text("•  " + locale.Text(change)).Style(s.FixedLineHeight(22)).Selectable()
			}
		}).Style(s.Width(s.Fill), s.Gap(10), s.Padding(18))
	}
}
func (f form) trash() {
	empty := signal(f.flags, "trashCleared", false)
	mygo.Show(empty, func() {
		mygo.Text(locale.EmptyTrash()).Style(s.AlignSelf(s.Center), s.PaddingY(52), s.TextColor(s.Palette.TextMuted))
	}, func() {
		f.group(locale.RecentlyDeleted(), field{"untitled", locale.MyDocumentsToday(), func() {
			button(locale.RestoreAction(), func() { empty.Set(true) })
			button(locale.DeletePermanently(), func() { empty.Set(true) })
		}, true})
		button(locale.EmptyTrashAction(), func() { empty.Set(true) })
	})
}
func (f form) agent() {
	c := mygo.Current()
	snippet := func(title, desc, content string) {
		ui.Card(func() {
			mygo.Text(title).Style(s.FontWeight(600), s.FontSize(16))
			mygo.Text(desc).Style(s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
			mygo.Row().Style(s.Width(s.Fill), s.Padding(6, 10), s.Gap(8), s.Radius(9), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
				mygo.Text(content).Selectable().Style(s.Font("Menlo"), s.FontSize(13), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0))
				ui.IconButton("copy", locale.CopyNamed(title)).OnClick(func() { c.WriteClipboard(content); c.Toast(locale.Copied()) })
			})
			if title == "CLI" {
				button(locale.InstallCommand(), func() { f.act(locale.InstallCommand()) })
			}
		}).Style(s.Padding(16), s.Gap(10), s.Width(s.Fill))
	}
	if !f.RowsOnly {
		snippet(locale.InstallTheSkill(), locale.PasteThisLineToYourAgentItInstalls(), "npx skills add s1dashu/quiet-md")
		snippet(locale.LetYourAgentSetItUp(), locale.OrCopyThisToYourAgent(), locale.InstallPrompt())
		snippet("CLI", locale.CliHint(), locale.CliExample())
	}
	f.group("", f.choice("showOpenedDocumentsOn", locale.ChooseWhereQuietAppearsWhenAnAgentOpens(), 0, locale.AnotherScreen(), locale.ThisScreen(), locale.SwitchInTheBackground()))
}
func (f form) sync() {
	enabled := signal(f.flags, "cloudSync", false)
	f.group("", toggle("cloudSync", locale.YourNotesStayOnThisComputerAsOrdinary(), enabled))
	if f.RowsOnly {
		return
	}
	mygo.Show(enabled, func() {
		signed := signal(f.flags, "demoSignIn", false)
		mygo.Show(signed, func() {
			f.group(locale.Account(), f.action("waysToSignIn", locale.DemoAccount(), locale.Manage()), f.action("whereYouReSignedIn", locale.ThisComputer(), locale.ViewAction()), f.action("cloudStorage", locale.Label12MBUsed(), locale.ManageStorage()))
			f.group(locale.Folder(), f.toggle("myDocuments", locale.Synced(), true), f.action("addFolder", locale.UseFoldersOnYourComputerInPlace(), locale.AddFolder()))
			f.group(locale.MirrorToAGitRepository(), f.input("repositoryAddress", "", "https://…"), f.input("branch", "", "main"), f.action("accessToken", locale.TheDemoDoesNotStoreCredentials(), locale.SaveAndPush()))
			button(locale.SignOut(), func() { signed.Set(false) })
		}, func() {
			ui.Card(func() {
				mygo.Text(locale.UseTheseFoldersOnAllYourComputers()).Style(s.FontSize(16), s.FontWeight(600))
				mygo.Text(locale.SignInThenTurnSyncOnForThe()).Style(s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
				for _, name := range []string{locale.SignInWithGoogle(), locale.SignInWithApple(), locale.SignInWithEmail()} {
					button(name, func() { signed.Set(true) }).Style(s.Width(s.Fill))
				}
			}).Style(s.Width(s.Fill), s.Padding(18), s.Gap(12))
			f.group(locale.YourOwnServer(), f.input("pairingLink", "", "https://…/pair#…"), f.action("Cloudflare", locale.CloudflareHint(), locale.Connect()))
		})
	})
}
func (f *State) ResetShortcuts() {
	for _, b := range bindings {
		if v := f.keys[b.label]; v != nil {
			key, _ := shortcut(b.shortcut)
			v.Set(key)
		}
	}
}
func (f form) shortcuts() {
	if f.RowsOnly {
		f.shortcutRows("")
		return
	}
	q := mygo.NewSignal("")
	ui.Field(q, ui.FieldProps{Placeholder: locale.SearchShortcuts()})
	mygo.DynamicOn(q.Get, f.shortcutRows)
}
func (f form) shortcutRows(query string) {
	groups := map[string][]field{}
	for _, b := range bindings {
		if f.SingleDocument && tabShortcut(b.label) {
			continue
		}
		key, _ := shortcut(b.shortcut)
		value := signal(f.keys, b.label, key)
		if !locale.Matches(b.label, query) && !strings.Contains(strings.ToLower(value.Peek().String()), strings.ToLower(strings.TrimSpace(query))) {
			continue
		}
		groups[b.group] = append(groups[b.group], field{b.label, "", func() {
			mygo.ShortcutRecorder(value).Label(locale.Text(b.label)).Placeholder(locale.NotSet()).Style(s.Width(162))
			ui.IconButton("undo", locale.ResetPrefix()+locale.Text(b.label)).OnClick(func() { value.Set(key) })
		}, true})
	}
	if len(groups) == 0 {
		mygo.Text(locale.NoMatchingShortcuts())
	}
	for _, group := range []string{"global", "appAndWindow", "document", "edit", "textStyles", "paragraphsAndBlocks"} {
		if rows := groups[group]; len(rows) > 0 {
			f.group(locale.Text(group), rows...)
		}
	}
}
