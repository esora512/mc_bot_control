package bot

// Chat on the bot page: what's said in game (and joins, leaves, deaths, Discord), and saying something back from
// the browser. A web message goes through the same spam limits and mutes as in game, under the owner's name and
// the browser's address, and shows as "[web] <name> ..." so everyone knows where it came from.

import (
	"errors"
	"strings"
	"time"
	"unicode"
)

type ChatLine struct {
	Id    int64  `json:"id"`
	Time  int64  `json:"time"`
	Name  string `json:"name"`
	Msg   string `json:"msg"`
	Event bool   `json:"event,omitempty"` // a join, a leave, a death...
}

const botChatKeep = 60
const botChatMax = 100 // characters a web message may have

// HearChat keeps what's said (a world chat listener; on the game loop)
func (m *BotManager) HearChat(name, msg string, event bool) {
	m.chatSeq++
	m.chat = append(m.chat, ChatLine{Id: m.chatSeq, Time: time.Now().Unix(), Name: stripColours(name), Msg: stripColours(msg), Event: event})
	if len(m.chat) > botChatKeep {
		m.chat = m.chat[len(m.chat)-botChatKeep:]
	}
}

// stripColours removes the game's "§x" colour codes
func stripColours(s string) string {
	var b strings.Builder
	skip := false
	for _, r := range s {
		switch {
		case skip:
			skip = false
		case r == '§':
			skip = true
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Say sends a chat message from the bot page
func (m *BotManager) Say(w World, b *Bot, msg, ip string) (string, error) {
	msg = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, stripColours(msg))) // no colour codes (the whole "§x"), no control characters
	if msg == "" {
		return "", errors.New("say something")
	}
	if strings.HasPrefix(msg, "/") {
		return "", errors.New("commands only work in game")
	}
	if r := []rune(msg); len(r) > botChatMax {
		msg = string(r[:botChatMax])
	}
	if w.IsBanned(b.Owner, ip) {
		return "", errors.New("you're banned")
	}
	if err := w.ChatCheck(b.Owner, ip); err != nil { // the same limits and mutes as in game
		return "", err
	}
	w.BroadcastWorldMsg("§7[web]§f <" + b.Owner + "> " + msg)
	w.RelayChat(b.Owner+" (web)", msg)
	return "Sent", nil
}

// online: the people in game (not bots)
func online(w World) []string {
	names := []string{}
	for _, pl := range w.Players() {
		if !pl.IsBot && pl.Ready {
			names = append(names, pl.Username)
		}
	}
	return names
}
