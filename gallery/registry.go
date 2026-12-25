// Package gallery shows every component live, in every palette.
package gallery

import (
	"embed"
	"fmt"
	"go/scanner"
	"go/token"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Entry is one page: a component or an engine foundation.
type Entry struct {
	// ID is 1–501 for components, 0 for foundations.
	ID       int
	Name, Zh string
	Category string
	Summary  string
	Demo     func(log func(string))
}

type Category struct {
	Key, Name, Zh string
	Icon          *pixel.Sprite
}

var Categories = []Category{
	{"foundations", "Foundations", "基础", icon.Palette},
	{"layout", "Layout", "布局", icon.Grid},
	{"text", "Text", "文字", icon.FileText},
	{"display", "Display", "展示", icon.Image},
	{"input", "Input", "输入", icon.Edit},
	{"feedback", "Feedback", "反馈", icon.Info},
	{"navigation", "Navigation", "导航", icon.Map},
	{"data", "Data", "数据", icon.List},
	{"overlay", "Overlay", "浮层", icon.Copy},
	{"datetime", "Date & Time", "日期时间", icon.Calendar},
	{"chart", "Chart", "图表", icon.Sort},
	{"diagram", "Diagram", "图解", icon.Link},
	{"game", "Game", "游戏", icon.Gamepad},
	{"fx", "Effects", "特效", icon.Sparkle},
	{"chat", "Chat", "聊天", icon.Chat},
	{"media", "Media", "媒体", icon.Music},
	{"code", "Code", "代码", icon.Code},
	{"account", "Account", "账户", icon.User},
	{"files", "Files", "文件", icon.Folder},
	{"project", "Project", "项目", icon.Flag},
	{"shop", "Shop", "商店", icon.Cart},
	{"agent", "Agent", "智能体", icon.Robot},
	{"desk", "Desk", "桌面", icon.Save},
	{"tabletop", "Tabletop", "桌游", icon.Crown},
}

var entries = slices.Concat(foundationEntries, layoutEntries, textEntries, displayEntries, inputEntries, controlEntries, feedbackEntries, navigationEntries, dataEntries, recordEntries, overlayEntries, popupEntries, datetimeEntries, timeEntries, chartEntries, plotEntries, gameEntries, rpgEntries, screenEntries, lootEntries, fxEntries, screenFxEntries, chatEntries, mailEntries, mediaEntries, studioEntries, codeEntries, debugEntries, accountEntries, playerEntries, filesEntries, storageEntries, projectEntries, teamEntries, shopEntries, marketEntries, agentEntries, guildEntries, deskEntries, retroEntries, tabletopEntries, parlorEntries, diagramEntries)

func Entries() []Entry { return entries }

func (e Entry) Slug() string {
	s := strings.ToLower(strings.ReplaceAll(e.Name, " ", "-"))
	if e.ID == 0 {
		return s
	}
	return fmt.Sprintf("%03d-%s", e.ID, s)
}

func (e Entry) Path() string {
	if e.ID == 0 {
		return "/f/" + e.Slug()
	}
	return "/c/" + e.Slug()
}

//go:embed demos_*.go
var demoFiles embed.FS

// Code is the source of the entry's demo function.
func (e Entry) Code() string {
	name := funcName(e.Demo)
	files, err := demoFiles.ReadDir(".")
	if err != nil {
		panic(err)
	}
	for _, f := range files {
		b, err := demoFiles.ReadFile(f.Name())
		if err != nil {
			panic(err)
		}
		// A Windows checkout may bring CRLF.
		if src, ok := declaration(strings.ReplaceAll(string(b), "\r\n", "\n"), name); ok {
			return src
		}
	}
	panic("gallery: no source for " + name)
}

func funcName(f any) string {
	n := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
	return n[strings.LastIndex(n, ".")+1:]
}

// declaration cuts the top-level func name out of src.
func declaration(src, name string) (string, bool) {
	// Scans one func only: parsing all delayed startup.
	at := strings.Index(src, "\nfunc "+name+"(")
	if at < 0 {
		return "", false
	}
	src = src[at+1:]
	file := token.NewFileSet().AddFile("", -1, len(src))
	var sc scanner.Scanner
	sc.Init(file, []byte(src), nil, 0)
	depth, end := 0, 0
	for {
		pos, tok, _ := sc.Scan()
		switch tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			depth--
			end = file.Offset(pos) + 1
		case token.SEMICOLON:
			if depth == 0 {
				return src[:end], sc.ErrorCount == 0
			}
		case token.EOF:
			return "", false
		}
	}
}
