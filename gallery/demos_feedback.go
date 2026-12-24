package gallery

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var feedbackEntries = []Entry{
	{106, "Progress", "进度条", "feedback", "A bar that fills chunk by chunk. Below zero, a block runs back and forth.", demoProgress},
	{107, "Spinner", "转圈器", "feedback", "Eight frames of beads going round. It keeps turning under Reduce Motion: it means work.", demoSpinner},
	{108, "Meter", "计量条", "feedback", "A level that turns Warn past a mark and Bad past the next.", demoMeter},
	{109, "Skeleton", "骨架屏", "feedback", "Dithered stand-ins with a shine sweeping across in steps.", demoSkeleton},
	{110, "Alert", "提示框", "feedback", "A framed callout: info, success, warning or danger, with an optional ×.", demoAlert},
	{111, "Banner", "横幅", "feedback", "A full-width strip with actions and a ×.", demoBanner},
	{112, "EmptyState", "空状态", "feedback", "NO ITEMS over an empty chest, and something to do about it.", demoEmptyState},
	{113, "ErrorState", "错误态", "feedback", "GAME OVER, a CONTINUE? countdown, and CONTINUE. The gallery's own errors use it.", demoErrorState},
	{114, "SuccessState", "通关", "feedback", "STAGE CLEAR! The stars pop in one by one.", demoSuccessState},
	{115, "LoadingScreen", "加载画面", "feedback", "NOW LOADING with stepping dots and a tip every four seconds.", demoLoadingScreen},
	{116, "DotsLoader", "点点加载", "feedback", "Three dots hopping in turn.", demoDotsLoader},
	{117, "BarsLoader", "柱状加载", "feedback", "Five bars rising and falling, a step apart.", demoBarsLoader},
	{118, "Hourglass", "沙漏", "feedback", "Sand falls in steps, then the glass flips.", demoHourglass},
	{119, "Toast", "吐司", "feedback", "Short messages at the bottom, three at a time, each for a few seconds. Some can be undone.", demoToast},
	{120, "InlineMessage", "行内提示", "feedback", "A small warning or check note under a field.", demoInlineMessage},
	{121, "CountUp", "计数", "feedback", "Numbers count up in steps, the way scores should.", demoCountUp},
	{122, "Pulse", "脉冲", "feedback", "A dithered ring grows around what wants attention.", demoPulse},
	{123, "LevelUp", "升级", "feedback", "LEVEL UP! slides in with sparkles when the level rises.", demoLevelUp},
	{124, "Achievement", "成就", "feedback", "A trophy card slides in, waits, and slides away.", demoAchievement},
	{125, "ComboCounter", "连击", "feedback", "×12 COMBO! It pops a dot bigger with every hit.", demoComboCounter},
	{126, "ContinuePrompt", "继续？", "feedback", "CONTINUE? YES or NO before the count runs out.", demoContinuePrompt},
	{127, "SaveIndicator", "存档指示", "feedback", "A floppy spins while saving, then SAVED with a check.", demoSaveIndicator},
	{128, "BusyOverlay", "加载遮罩", "feedback", "A checker veil and spinner over busy content; it takes the pointer and the focus.", demoBusyOverlay},
	{129, "ReadyGo", "预备开始", "feedback", "3, 2, 1, GO! in big digits, a second each.", demoReadyGo},
	{130, "Shake", "抖动", "feedback", "Jolts its child side to side, for a wrong answer.", demoShake},
}

// deadline is busy until the moment set in until.
func deadline() (until *ui.Signal[time.Time], busy *ui.Memo[bool]) {
	until = ui.NewSignal(time.Time{})
	now := pixel.At(func(time.Time) time.Time { return until.Get() })
	return until, ui.NewMemo(func() bool { return now.Get().Before(until.Get()) })
}

func demoProgress(log func(string)) {
	k := pixel.K()
	progress := ui.NewSignal(0.3)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		feedback.Progress("Download", progress, feedback.ProgressOptions{Percent: true})
		feedback.Progress("Searching", -1.0, feedback.ProgressOptions{})
		ui.Row().Style(s.Gap(k.D(4))).Children(func() {
			input.Button("+10%", func() {
				progress.Set(min(1, progress.Peek()+0.1))
				log(fmt.Sprintf("%.0f%%", progress.Peek()*100))
			}, input.ButtonOptions{Size: input.Small})
			input.Button("RESET", func() {
				progress.Set(0)
				log("reset")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoSpinner(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Center)).Children(func() {
		for sc := 1; sc <= 3; sc++ {
			feedback.Spinner(fmt.Sprintf("Loading ×%d", sc), feedback.SpinnerOptions{Scale: sc})
		}
	})
}

func demoMeter(log func(string)) {
	k := pixel.K()
	heat := ui.NewSignal(0.5)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		feedback.Meter("Heat", heat, feedback.MeterOptions{Warning: 0.6, Critical: 0.85})
		input.Slider("Heat level", heat, input.SliderOptions{}).OnChange(func() {
			log(fmt.Sprintf("heat %.2f", heat.Peek()))
		})
	})
}

func demoSkeleton(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(10))).Children(func() {
		feedback.Skeleton(feedback.SkeletonOptions{Avatar: true})
		feedback.Skeleton(feedback.SkeletonOptions{Lines: 2, Width: 120})
	})
}

func demoAlert(log func(string)) {
	k := pixel.K()
	closed := ui.NewSignal(false)
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		feedback.Alert("Did you know?", "Pressing P paints the world anew.", feedback.AlertOptions{Kind: feedback.Info})
		feedback.Alert("Quest complete", "The princess was in this castle.", feedback.AlertOptions{Kind: feedback.Success})
		feedback.Alert("Low on potions", "Two left. Shop before the boss.", feedback.AlertOptions{Kind: feedback.Warning})
		pixel.Show(func() bool { return !closed.Get() }, func() {
			feedback.Alert("Save corrupted", "Just kidding. Close me.", feedback.AlertOptions{Kind: feedback.Danger, Closable: true, OnClose: func() {
				closed.Set(true)
				log("closed")
			}})
		})
	})
}

func demoBanner(log func(string)) {
	actions := options("update", "UPDATE", "later", "LATER")
	feedback.Banner("A new patch is out: slimes now bounce higher.", feedback.BannerOptions{Kind: feedback.Info,
		Actions: actions, Dismissable: true,
		OnAction:  func(id string) { log(labelOf(actions, id)) },
		OnDismiss: func() { log("dismissed") },
	})
}

func demoEmptyState(log func(string)) {
	feedback.EmptyState("Your inventory is empty.", feedback.EmptyStateOptions{Action: "VISIT SHOP", OnAction: func() { log("off to the shop") }})
}

func demoErrorState(log func(string)) {
	tries := ui.NewSignal(0)
	// A new key starts a fresh countdown.
	pixel.DynamicOn(tries.Get, func(int) {
		feedback.ErrorState("The slime won this round.", feedback.ErrorStateOptions{OnContinue: func() {
			tries.Set(tries.Peek() + 1)
			log(fmt.Sprintf("continue #%d", tries.Peek()))
		}})
	})
}

func demoSuccessState(log func(string)) {
	k := pixel.K()
	replays := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		pixel.DynamicOn(replays.Get, func(int) {
			feedback.SuccessState("All 99 coins found.", feedback.SuccessStateOptions{})
		})
		input.Button("REPLAY", func() {
			replays.Set(replays.Peek() + 1)
			log("replay")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoLoadingScreen(log func(string)) {
	feedback.LoadingScreen(feedback.LoadingScreenOptions{Tips: []string{
		"Tip: slimes fear the color red.", "Tip: press P to change the palette.", "Tip: save often. The dragon does not wait.",
	}})
}

func demoDotsLoader(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		feedback.DotsLoader("Thinking", feedback.DotsLoaderOptions{})
		pixel.Text("The wizard is thinking", pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoBarsLoader(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		feedback.BarsLoader("Tuning", feedback.BarsLoaderOptions{})
		pixel.Text("Tuning the chiptune", pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoHourglass(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		feedback.Hourglass("Waiting", feedback.HourglassOptions{})
		pixel.Text("The turn passes", pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoToast(log func(string)) {
	k := pixel.K()
	toasts, sent := listSignal[feedback.Toast](), map[string]feedback.Toast{}
	add := func(t feedback.Toast) {
		t.ID = fmt.Sprint(len(sent) + 1)
		sent[t.ID] = t
		toasts.Set(append(slices.Clip(toasts.Peek()), t))
	}
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		input.Button("SAVE GAME", func() {
			add(feedback.Toast{Message: "Game saved."})
			log("toast: saved")
		}, input.ButtonOptions{Size: input.Small})
		input.Button("DROP SWORD", func() {
			add(feedback.Toast{Message: "You dropped the sword.", Action: "UNDO", For: 5 * time.Second})
			log("toast: dropped")
		}, input.ButtonOptions{Size: input.Small})
	})
	feedback.Toasts(toasts, feedback.ToastsOptions{OnAction: func(id string) { log(sent[id].Action + ": " + sent[id].Message) }})
}

func demoInlineMessage(log func(string)) {
	k := pixel.K()
	hero := ui.NewSignal("")
	ui.Column().Style(s.Gap(k.D(3))).Children(func() {
		root, _ := input.TextInput("Hero name", hero, input.TextInputOptions{Placeholder: "Your name"})
		root.OnChange(func() { log("name " + hero.Peek()) })
		pixel.Show(func() bool { return hero.Get() == "" }, func() {
			feedback.InlineMessage("A hero needs a name.", feedback.InlineMessageOptions{Kind: feedback.Danger})
		}, func() {
			feedback.InlineMessage("That name is free!", feedback.InlineMessageOptions{Kind: feedback.Success})
		})
	})
}

func demoCountUp(log func(string)) {
	k := pixel.K()
	score := ui.NewSignal(0)
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		feedback.CountUp(score.Get, feedback.CountUpOptions{Scale: 2, Slot: pixel.Accent})
		for _, add := range []int{100, 1000} {
			input.Button(fmt.Sprintf("+%d", add), func() {
				score.Set(score.Peek() + add)
				log(fmt.Sprintf("score %d", score.Peek()))
			}, input.ButtonOptions{Size: input.Small})
		}
	})
}

func demoPulse(log func(string)) {
	feedback.Pulse(feedback.PulseOptions{}, func() {
		input.IconButton(pixel.Fixed(icon.Mail), "New mail", func() { log("mail opened") }, input.IconButtonOptions{})
	})
}

func demoLevelUp(log func(string)) {
	k := pixel.K()
	level := ui.NewSignal(4)
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		input.Button("GAIN XP", func() {
			level.Set(level.Peek() + 1)
			log(fmt.Sprintf("level %d", level.Peek()))
		}, input.ButtonOptions{Size: input.Small})
		feedback.LevelUp(level.Get, feedback.LevelUpOptions{})
	})
}

func demoAchievement(log func(string)) {
	k := pixel.K()
	cue := ui.NewSignal(0)
	titles := []string{"Pressed Start", "Slime Tamer", "Touched Grass", "Read the Manual"}
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		input.Button("UNLOCK", func() {
			cue.Set(cue.Peek() + 1)
			log("unlocked " + titles[cue.Peek()%len(titles)])
		}, input.ButtonOptions{Size: input.Small})
		// A card's title is fixed, so each unlock makes one.
		pixel.DynamicOn(cue.Get, func(n int) {
			shown := ui.NewSignal(0)
			feedback.Achievement(titles[n%len(titles)], feedback.AchievementOptions{Cue: shown.Get})
			if n > 0 {
				ui.AfterFrame(func() { shown.Set(1) })
			}
		})
	})
}

func demoComboCounter(log func(string)) {
	k := pixel.K()
	combo := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		ui.Row().Style(s.Gap(k.D(4))).Children(func() {
			input.Button("HIT", func() {
				combo.Set(combo.Peek() + 1)
				log(fmt.Sprintf("combo %d", combo.Peek()))
			}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
			input.Button("MISS", func() {
				combo.Set(0)
				log("combo broken")
			}, input.ButtonOptions{Size: input.Small})
		})
		feedback.ComboCounter(combo.Get, feedback.ComboCounterOptions{})
	})
}

func demoContinuePrompt(log func(string)) {
	k := pixel.K()
	prompts := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		pixel.DynamicOn(prompts.Get, func(int) {
			feedback.ContinuePrompt(feedback.ContinuePromptOptions{
				OnYes:     func() { log("yes: one more go") },
				OnNo:      func() { log("no: thanks for playing") },
				OnTimeout: func() { log("time up") },
			})
		})
		input.Button("AGAIN", func() {
			prompts.Set(prompts.Peek() + 1)
			log("again")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoSaveIndicator(log func(string)) {
	k := pixel.K()
	c := ui.Current()
	until, saving := deadline()
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		b := input.Button("SAVE", func() {
			until.Set(c.Now().Add(1500 * time.Millisecond))
			log("saving")
		}, input.ButtonOptions{Size: input.Small}).Disabled(saving)
		pixel.Park(b, saving.Get)
		feedback.SaveIndicator(saving, feedback.SaveIndicatorOptions{})
	})
}

func demoBusyOverlay(log func(string)) {
	k := pixel.K()
	c := ui.Current()
	until, busy := deadline()
	motto := ui.NewSignal("")
	feedback.BusyOverlay(busy, feedback.BusyOverlayOptions{}, func() {
		ui.Column().Style(s.Gap(k.D(4)), s.Padding(k.D(4))).Children(func() {
			root, _ := input.TextInput("Guild motto", motto, input.TextInputOptions{Placeholder: "We came, we saved"})
			root.OnChange(func() { log("motto " + motto.Peek()) })
			input.Button("SEND", func() {
				until.Set(c.Now().Add(2 * time.Second))
				log("sending…")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoReadyGo(log func(string)) {
	k := pixel.K()
	start := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		input.Button("START", func() {
			start.Set(start.Peek() + 1)
			log("ready")
		}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
		feedback.ReadyGo(feedback.ReadyGoOptions{Cue: start.Get, OnDone: func() { log("GO!") }})
	})
}

func demoShake(log func(string)) {
	k := pixel.K()
	shake, secret := ui.NewSignal(0), ui.NewSignal("")
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		feedback.Shake(feedback.ShakeOptions{Cue: shake.Get}, func() {
			input.PasswordInput("Password", secret, input.PasswordInputOptions{Placeholder: "Speak, friend"})
		})
		input.Button("ENTER", func() {
			shake.Set(shake.Peek() + 1)
			log("wrong password")
		}, input.ButtonOptions{Size: input.Small})
	})
}
