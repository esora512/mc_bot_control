# mc_bot_control

Helper bots for Minecraft Beta 1.7.3 servers, run from a second monitor: every player gets a bot that mines, builds
what you plan in the browser (map, side view, top view or a free-camera 3D view), crafts, smelts, fights, swims, uses
doors and beds, and keeps a home chest. It's a real player on the server, so everyone sees it work.

For now it's an addon for [retromc](https://github.com/esora512/retromc) (`retromc/`). A port to
[BetrockPlusPlus](https://github.com/esora512/BetrockPlusPlus) as a native addon is planned.

## Building with retromc

retromc's `go.mod` requires this addon, so in retromc `go build -tags bots` builds the server with the version of the
bots that retromc pins (move it on with `go get github.com/esora512/mc_bot_control@main` there).

To build with your local changes here, check out both repositories next to each other and run `./build.sh` here:

```
parent/
  retromc/
  mc_bot_control/
```

`build.sh` builds retromc with `-tags bots` (retromc's `bots.go` imports this addon) through a temporary Go
workspace, and leaves `retromc-bots` in the retromc checkout. Another retromc path: `RETROMC=/path/to/retromc ./build.sh`.
For editing, a `go.work` above both checkouts (`go work init ./retromc ./mc_bot_control`) does the same for your editor
and `go build -tags bots` in retromc.

The addon plugs into retromc's `addon` package: the bots tick with the world, save with it (`saves/bots.json`), add
`/bot` and `/bots`, and serve the bot page. Run the server with `--web localhost:8080` (or `BOT_WEB_ADDR`) and open
http://localhost:8080/bot/.

## Building for Betrock++

`bpp/` is the bots as a Betrock++ addon. It needs addon API 7, which is on the `bot-player` branch of
https://github.com/esora512/betrockplusplus (not upstream yet). With that checkout next to this one:

```
./build-bpp.sh   # BPP=path/to/betrockplusplus if it's elsewhere
```

Copy `bots.so` into the server's `addons/` folder. Settings come from the environment: `BOT_WEB_ADDR` (default
`localhost:8080`), `BOT_DATA` (where bots are saved, default `bots`), `BOT_SPAWN` (`x,y,z`, the world spawn the bots
go back to). A bot is a player named `~Owner` without a client: it acts through the API, the way a client's packets would. Sign in on the page with the code from `/bot link`;
there are no passwords, claims or bans on Betrock++. Spawn protection stops bots from digging near spawn, as it does players.

## Layout

- `bot/`: the bots (Go, package `bot`). They see the server through the `World` interface in `bot/host.go` (blocks,
  containers, players, mobs, chat) and act through it (move, dig, place, hit, shoot...); a bot's player is a `Body`
- `bot/web/bot/`: the page (plain HTML and JavaScript, WebGL for 3D), embedded in the binary
- `retromc/`: the retromc adapter: `World` on retromc's packages, where a bot's actions go through the same code as a
  connected player's (retromc's `packethandler/actions.go`), and the hookup to retromc's `addon` package
- `bpp/`: the Betrock++ adapter (cgo, built as a shared library): a bot is a player without a client (the API's
  `addPlayer`) and acts through the API's player actions
- `retromc/zz_*_test.go`: scenario tests on a real world, skipped unless `HARNESS=1` (e.g.
  `HARNESS=1 go test -run TestFightRealtime -v ./retromc`); `TestBotHarness` with `HARNESS_WEB=127.0.0.1:8181`
  runs a bot with the page for trying things in a browser

## The bots
Every player can own one helper bot. It's a real player on the server (named `~yourname`, a name no client can join with), so others see it walking, digging and fighting. It digs at normal survival speed through the same code as a real dig packet, so reach, claims, tool wear and drops all apply. It only tunnels through natural blocks, never next to water or lava, and only goes for ores it can see (no x-ray). It swims across water when there's no way round, at the surface only (it never dives), and water breaks its fall.

In game: `/bot spawn`, `/bot mine stone 64`, `/bot come`, `/bot home` (next to a chest: it empties its bag there when full or done, and takes tools and food from it), `/bot fetch <item>` (get something from the home chest, e.g. `iron_pickaxe`), `/bot deposit`, `/bot give` / `/bot take` (hand items over when you stand next to it), `/bot hold <1-9>` (which hotbar slot it uses; turns auto tools off), `/bot autotool on|off`, `/bot collect` (pick up items within 48 blocks, and go back to where it last died for its things; they vanish after 5 minutes), `/bot kill` (stuck? it dies where it is, dropping what it carries there, and comes back at the world spawn; also a button on the page), `/bot stop`, `/bot despawn`, `/bot status`. With auto tools on it picks the best tool for each block and keeps tools that wouldn't help from wearing out.

From the browser: start the server with `--web localhost:8080` (or `BOT_WEB_ADDR`), open http://localhost:8080/bot/, and sign in with your name and the code from `/bot link` (offline accounts can use their `/register` password). The page shows an isometric map around the bot (drawn like [beta-map](https://github.com/esora512/beta-map); blocks nobody could see show as dark rock), its bag, what it got done and a log. Click the map to send it somewhere or to make a chest its home. The page also shows the home chest; click a stack to have the bot fetch it. When a job needs a tool the bot doesn't have (say its pickaxe broke), it goes home for the best one in the chest by itself. Any chest can be home (a double chest counts as one), except one in someone else's claim; if a claim comes later, it only unloads there. You can also rearrange the home chest from the page: drag a stack onto another slot, or pick it and press **Move** (like stacks merge, others swap places). The map has three detail levels (4, 8 and 12 px blocks), is lit like the game (sky and torch light, a sun that moves with the time of day and casts shadows, night with stars), and the bot carries a lantern so its tunnels stay visible.

The page also has the in-game chat (with joins, leaves, deaths and Discord messages) and who's online, and you can answer from it: your message shows in game as `[web] <yourname> ...` and goes to Discord like any chat. Web messages go through the same spam limits and mutes as in game (by name and address), and commands don't work from there. A tab in the background counts unread messages in its title.

### Combat (real time)
Fights are vanilla Beta: mobs attack in real time, and hits land whenever you swing. PvP is on (as on retromc).

The bot fights in real time too. **Attack** on a mob (click it on the map or in 3D), the **Fight** button (the closest monster within 16 blocks) or `/bot attack [id]` sends it after that mob: it walks up and keeps swinging what it holds, twice a second, and each swing also hits every other monster within reach, so a crowd goes down together. When the target's dead it takes on the next monster within 8 blocks, and when none are left it goes back to what it was doing (mining, building). **Stop fighting** (or `/bot flee`) calls it off. With **auto-defend** on (the default; the button next to Auto tools, or `/bot defend on|off`), whatever it's doing, it hits back at monsters that come within reach, and if something hurts it from further off (an arrow) it goes after it. **Players:** with auto-defend on, a player who hits it (or shoots it) gets the same treatment: it goes after them, sword or bow, until they're dead, gone (logged off, another world, creative) or more than 72 blocks away, or until you give it another order; then it goes back to what it was doing. Its owner's hits never count, so you can punch your own bot. It fights with whatever it holds, so give it a sword (and turn Auto tools off, or it switches back to a pickaxe to mine) before you leave it alone for long; with a pickaxe or bare hands a few zombies can kill it. It eats when it's hurt, as before.

**Bows:** holding a bow, with arrows in its bag, it shoots instead: from up to 16 blocks, whenever it can see the mob, aiming where the mob will be (an arrow each half second; it stays where it is, or walks to about 12 blocks from a mob out of range or out of sight). They're real arrows, as a player's bow shoots, fully drawn and without spread: 4 damage and a knockback on a hit, and something stepping in the way gets hit instead. They're used up (they can be picked up where they land). With auto-defend on it also shoots monsters coming for it from that far. Out of arrows, the bow is just a stick: it walks up and hits with it (1 damage), until you give it arrows, a sword, or call it off.

While it fights, or monsters close by are after it, the fight panel lists them with their health bars (its target first, outlined in gold; click one to go after it instead), and the 3D view shows a health bar over each of them.

The page's item pictures are from [ProgrammerArt](https://github.com/deathcap/ProgrammerArt) by deathcap (CC BY 4.0), see `bot/web/bot/CREDITS.txt`.

### Crafting and building
`/bot craft <thing> [times]` (or the Craft panel: a grid like the game's recipe book, the name shows when you point at one; click crafts one, right-click as many as it can): planks, sticks, crafting table, torches, tools, chests, furnaces, ladders, fences, stairs, doors... 2x2 recipes anywhere, the rest at a crafting table (it walks to one within 24 blocks, or puts its own down and picks it up again after). Recipes are checked against the server's own crafting code at start.

`/bot smelt <item id> [count]` (or Smelt in the Craft panel): it fills a free furnace nearby (or puts its own down, and takes it back after) with the items and enough fuel from its bag (coal, logs, planks or sticks), waits next to it and takes out what comes out: 10 seconds an item, like any furnace. Out of fuel, it takes the rest back.

Building: press **Build** on the map and click the side of a block to plan one there (right-click takes one away). What you plan is what the bot holds: the build bar shows its hotbar, and clicking a slot makes it hold that (or use Hold in the Bag panel). Any block it can put down works, crafting tables, furnaces, chests, torches and coloured wool included. A chest it built can be made its home, and it may take things out of that one. Nothing is built until you press **Build it** (or `/bot build`): then the bot places the plan from what's in its bag, lowest layer first, at about 5 blocks a second, through the normal block placement code. It stops when it runs out of materials (and says what's missing) or when what's left would float. It can be attacked while it builds.

The **3D** view is the area in WebGL with a free camera, made for building: drag to look, the wheel (or + / −) zooms towards what the pointer is on, W A S D to fly (Space / Q up and down, Ctrl faster, F back to the bot). On a phone: one finger looks, a pinch zooms, two fingers moving together slide the camera. Clicking picks blocks with a ray, planned ones included, so you can build on what you planned. Shift + drag (or **Box**) drags a rectangle on the layer you started on; the wheel or ▲ ▼ then makes it taller (or deeper, for taking away), **Box: solid / hollow / walls** says what it becomes, and **Plan it** (Enter) adds it to the plan.

**Fill** plans the block you point at and every empty block under it, for filling holes. Right-clicking (or **Erase** on) a real block marks it to be taken away; the bot mines those first, top down. It only removes natural blocks and blocks it built itself (its own chests and furnaces only when they're empty), never other chests, signs, claimed blocks or anything next to water or lava. Outside build mode, clicking a block offers **Mine block** (`/bot dig x y z`), with the same rules; mining lots of one kind stays in the Orders panel. When the bot holds a block, a yellow outline shows where it would go, and **right-click** (or **Place** in the menu, or `/bot place x y z`) puts it there, no plan needed.

**Mine area** (next to Build) mines a whole box: drag over the blocks (on the map that's one layer, in the side view the slice), say how many layers deep (or how deep into the screen), and press **Mine it** (`/bot minearea x1 y1 z1 x2 y2 z2`, up to 4096 blocks). It goes like a lawnmower: the top layer first, so nothing falls into what it dug and it stands on the layer it works on, and in a layer row by row along the longer side, every other row backwards, so the next block is always next to the last one. It skips what it may not take (the same rules as Mine block), goes home to unload when the bag is full, and picks up what dropped at the end. Right-drag moves the map while selecting.

Digging down: **▼ / ▲** next to Cut (or Page Down / Page Up, or Shift + mouse wheel) slice the map one layer at a time, like Dwarf Fortress or Timberborn: what's at the slice is seen from above, layers under it get darker the deeper they are, and unexplored rock shows as a faint checker of blocks you can click. **Shift + drag** in build mode marks a whole rectangle on one layer: to dig out (Erase or the right button) or to fill with what the bot holds. Unexplored rock can be marked too; the bot digs in blind, and the page and its log only name a block once it's out in the open. **Clear plan** clears at once, with an Undo button for 15 seconds.

**Top** (next to Map and Side) looks straight down, like a floor plan: each column shows its highest block, darker the lower it is, with a shadow where the ground steps. It's the easy way to build: click (or drag with Rectangle / Shift) to paint cells on top of what's there; with a layer picked (▼ ▲) you paint exactly on that layer, so draw the floor, go a layer up, draw the walls, and so on. The block menu, right-click placing, Erase, Fill and Mine area work there too.

**Side view** shows the map as a cross-section through the bot, like Terraria: one vertical slice seen from the side, with the ground under it, so digging down is pointing at the block you want. Open cells show the next block behind them as a dim back wall; unexplored rock stays dark. Everything works there too: the block menu, building, Fill, Erase and Shift + drag rectangles (handy for shafts and tunnels). The slice follows the bot; ▼ ▲ (or Page Down / Up) move it further in or out, the Slice button puts it back on the bot, and < > turn which way you look.

Underground the bot digs its way down to where it has to build, never through what it built, and climbs back out of a shaft by jumping and putting a block (dirt, cobblestone, netherrack or stone from its bag) under itself.

Kill switch (players with the ban permission): `/bots off` calls every bot back and lets none out until `/bots on` (it stays off across restarts); `/bots stop <player>` calls one player's bot back; `/bots status` lists the bots that are out.

Limits: one bot per account, one running bot per IP address, 10 bots on the server. Bots keep their chunks loaded and are saved in `saves/bots.json`; the ones that were out come back after a restart. Behind your own reverse proxy, set `BOT_WEB_TRUST_PROXY=1` so the IP limit uses `X-Forwarded-For`.


### Food and the home chest
Food heals right away, as in Beta 1.7.3 (bread 2½ hearts, cooked porkchop 4, stew 5 and its bowl back...). The bot eats by itself when it's down to 7 hearts (outside fights), picking what fills it up with the least waste; click food in the Bag panel and **Eat** to feed it yourself (`/bot eat [slot]`). **Store** next to it takes just that stack to the home chest (`/bot store <slot>`), tools included; **Unload at home** still puts everything away at once.

### On a phone
The page works on phones too: tap a block for its menu, **hold a finger** on it for what a right-click does (put down the block it holds; erase while building), drag with one finger to move the map and **pinch** to zoom (two fingers also move it while selecting an area). While building, **Rectangle** stands in for Shift + drag. In the Craft panel the first tap says what it is, a second tap crafts it, and holding crafts as many as it can.

The red X where the bot died goes away once it's been back there (or after 6 minutes, when its things have vanished anyway); **Clear death mark** in Orders (`/bot forgetdeath`) takes it off right away.

### Doors and beds
The bot goes through wooden doors: it opens a closed one on its way and shuts it again behind itself (iron doors need redstone, so it goes around those). Click a door on the map for **Open / close door** (`/bot door x y z`).

At night **Sleep** in Orders sends it to the nearest bed within 32 blocks (or click a bed: **Sleep here**; `/bot sleep [x y z]`). It lies down, gets up in the morning (or when something attacks it, or when you give it another order) and goes back to what it was doing. Like a player's, its bed is where it comes back when it dies or respawns, as long as the bed is still there. On this server one sleeper is enough to skip the night, so a sleeping bot skips it for everyone.
