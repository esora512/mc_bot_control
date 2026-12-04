package retromc

// The bots as a retromc addon: retromc calls these at its load, tick and save points, for /bot and /bots, and
// for the bot page. A retromc built with -tags bots imports this package (retromc's bots.go).

import (
	"net/http"

	"github.com/esora512/mc_bot_control/bot"
	"github.com/leNicDev/retromc/addon"
	"github.com/leNicDev/retromc/entities"
	"github.com/leNicDev/retromc/level"
	"github.com/leNicDev/retromc/packethandler"
	"github.com/leNicDev/retromc/player"
)

func init() {
	addon.Register(&addon.Addon{
		Name: "bots",
		Load: func(w *level.World) {
			w.AddChatListener(bot.Bots.HearChat) // the bot page shows the chat
			bot.Bots.Load(Wrap(w))
		},
		Tick: func(w *level.World, t *entities.EntityTracker) {
			ww := Wrap(w)
			ww.tracker = t
			bot.TickBots(ww)
		},
		Save: func(w *level.World) { bot.Bots.SaveSync(Wrap(w)) },
		Web:  func(mux *http.ServeMux, w *level.World) { bot.RegisterWeb(mux, Wrap(w)) },
		Home: "/bot/",
		Commands: []addon.Command{
			{Name: "/bot", Help: "/bot <spawn | despawn | stop | kill | mine <block> [count] | come | home | deposit | give | take | status | link>",
				Run: func(w *level.World, pl *player.Player, args []string) bool {
					if pl.IsBot {
						return false
					}
					ww := Wrap(w)
					by := ww.bodyOf(pl)
					changed := bot.HandleBotCommand(ww, by, packethandler.RemoteIP(pl.Connection), args)
					ww.Sync(by)
					return changed
				}},
			{Name: "/bots", Help: "/bots <off | on | status | stop <player>> (the bot kill switch)", Mod: true,
				Run: func(w *level.World, pl *player.Player, args []string) bool {
					bot.HandleBotsAdmin(Wrap(w), pl.Username, args)
					return false
				}},
		},
	})
}
