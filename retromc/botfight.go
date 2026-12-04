package bot

// Real-time fighting: mobs fight as in vanilla Beta, and a bot told to attack a mob walks up to
// it and keeps swinging what it holds at it, and at the monsters around it, until none are left; then it goes back
// to what it was doing. Whatever it's doing, it hits back at monsters that come within reach.

import (
	"fmt"
	"github.com/leNicDev/retromc/packethandler"
	"github.com/leNicDev/retromc/player"
	"math"
	"sort"
	"strings"

	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/crafting"
	"github.com/leNicDev/retromc/entities"
	"github.com/leNicDev/retromc/inventory"
	"github.com/leNicDev/retromc/level"
)

const (
	botReach      = 3.2  // how far it hits (a player's reach is about 3 blocks for mobs)
	botSwingTicks = 10   // a swing every half second: a mob can't be hurt again sooner anyway (Beta's 10 ticks)
	botFightNear  = 8.0  // after its target, it takes on the monsters this close
	botFightGive  = 72.0 // a target further than this got away (an order reaches 64)
	botBowRange   = 16.0 // with a bow and arrows it shoots from up to this far (and it never misses)
	botBowStand   = 12.0 // walking up to shoot, it stops this close
	botArrowSpeed = 3.0  // a fully drawn bow's arrow, blocks a tick
	botArrowDrop  = 0.03 // what an arrow falls each tick (retromc's entities.arrowGravity)
)

// botShot: an arrow it shot at foe id (to count the kill if that arrow lands it)
type botShot struct {
	mob   int32
	name  string
	arrow *entities.Arrow
}

// foe: what it fights: a mob, or a player who hit it (with auto-defend on; never its owner)
type foe struct {
	m *entities.Mob
	p *player.Player
}

// foeOf: the mob or player with that id (zero foe: neither)
func foeOf(w *level.World, id int32) foe {
	if m, ok := w.Entities[id].(*entities.Mob); ok {
		return foe{m: m}
	}
	if p, ok := w.Players[id]; ok {
		return foe{p: p}
	}
	return foe{}
}

func (f foe) none() bool { return f.m == nil && f.p == nil }
func (f foe) id() int32 {
	if f.m != nil {
		return f.m.EntityId
	}
	return f.p.GetEntityId()
}
func (f foe) pos() (float64, float64, float64) {
	if f.m != nil {
		return f.m.X, f.m.Y, f.m.Z
	}
	return f.p.X, f.p.Y, f.p.Z
}

// alive: still there to fight, in dimension dim (a player in creative can't be hurt: that's over too)
func (f foe) alive(dim int32) bool {
	if f.m != nil {
		return f.m.HP > 0 && f.m.Dimension == dim
	}
	return f.p != nil && f.p.HP > 0 && f.p.Dimension == dim && !f.p.IsCreative && !f.p.AuthPending
}

// called: how the log names it: "the Zombie", or a player's name
func (f foe) called() string {
	if f.m != nil {
		return "the " + mobName(f.m)
	}
	return f.p.Username
}
func (f foe) hp() (int16, int16) {
	if f.m != nil {
		return max(0, f.m.HP), entities.MaxHealth(f.m.MobType)
	}
	return max(0, f.p.HP), 20
}
func distFoe(p *player.Player, f foe) float64 {
	x, y, z := f.pos()
	dx, dy, dz := x-p.X, y-p.Y, z-p.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// swing hits m with what it holds, like a player's attack (the item's damage, and wear on a tool or weapon), and
// the other monsters within reach with it
func (b *Bot) swing(w *level.World, f foe) {
	pl := b.pl
	b.swungAt = Bots.tick
	fx, fy, fz := f.pos()
	b.lookAt(fx, fy+1, fz)
	pl.MovementState.ArmSwing = true
	b.anim = "fight"
	dmg := int16(1)
	item := pl.Inventory.Items[pl.HotbarSlot]
	if item.TypeId != -1 {
		if d, given := packethandler.WeaponDamage(item.TypeId); given {
			dmg = d
			if crafting.HasDurability(item.TypeId) {
				item.Metadata++
				if item.Metadata >= crafting.Durability(item.TypeId) {
					b.event("Its %s broke", itemName(item.TypeId, 0))
					item = inventory.EmptyItem()
				}
				pl.Inventory.Items[pl.HotbarSlot] = item
				packethandler.SendHeldItem(w, pl)
			}
		}
	}
	// a sweep: what it aims at, and every other monster within reach, at once (it's often more than one)
	b.hitFoe(w, f, dmg)
	for _, e := range w.Entities {
		o, ok := e.(*entities.Mob)
		if !ok || o == f.m || o.HP <= 0 || o.Dimension != pl.Dimension || !isHostile(o) {
			continue
		}
		dx, dy, dz := o.X-pl.X, o.Y-pl.Y, o.Z-pl.Z
		if dx*dx+dy*dy+dz*dz <= botReach*botReach {
			b.hitMob(w, o, dmg)
		}
	}
}

// inReach: the closest live mob within reach (monsters only unless any is true)
func (b *Bot) inReach(w *level.World, any bool) *entities.Mob {
	var best *entities.Mob
	bd := botReach * botReach
	for _, e := range w.Entities {
		m, ok := e.(*entities.Mob)
		if !ok || m.HP <= 0 || m.Dimension != b.pl.Dimension || !any && !isHostile(m) {
			continue
		}
		dx, dy, dz := m.X-b.pl.X, (m.Y+0.9)-(b.pl.Y+0.9), m.Z-b.pl.Z
		if d := dx*dx + dy*dy + dz*dz; d < bd {
			best, bd = m, d
		}
	}
	return best
}

// defend: on any job but a fight, it hits back at a monster within reach (its job waits meanwhile). true: it did.
func (b *Bot) defend(w *level.World) bool {
	if b.NoDefend || b.Task.Kind == "fight" || b.asleep {
		return false
	}
	m := b.inReach(w, false)
	if m == nil && b.bowReady() { // with a bow: the monsters coming for it, from as far as it can shoot
		m = b.comingFor(w)
	}
	if m == nil {
		return false
	}
	if Bots.tick-b.swungAt >= botSwingTicks {
		b.attack(w, foe{m: m})
	}
	b.status, b.anim = "Fighting off a "+mobName(m), "fight"
	return true
}

// attackOrder: go after mob id (the attack order, real time)
func (b *Bot) attackOrder(w *level.World, args []string) (string, error) {
	var m *entities.Mob
	if len(args) > 0 {
		var id int
		if _, err := fmt.Sscan(args[0], &id); err != nil {
			return "", fmt.Errorf("attack what?")
		}
		mob, ok := w.Entities[int32(id)].(*entities.Mob)
		if !ok || mob.HP <= 0 || mob.Dimension != b.pl.Dimension {
			return "", fmt.Errorf("there's nothing to attack there")
		}
		m = mob
	} else if m = b.nearestFoe(w, 16); m == nil { // no target given: the closest monster
		return "", fmt.Errorf("there are no monsters around")
	}
	if distTo(b.pl, m) > 64 {
		return "", fmt.Errorf("that's too far away, pick one within 64 blocks")
	}
	resume := b.Task
	if resume.Kind == "fight" && b.resume != nil {
		resume = *b.resume
	}
	b.setTask(BotTask{Kind: "fight", Slot: int(m.EntityId)})
	if resume.Kind == "mine" || resume.Kind == "build" || resume.Kind == "area" {
		b.resume = &resume
	}
	b.event("Going after the %s", mobName(m))
	if why := b.whyNoBow(); why != "" {
		b.event("%s", why)
		return "Going after it (" + why + ")", nil
	}
	return "Going after it", nil
}

// fightBack: a player (not its owner) hurt it: it goes after them as after a mob, until they're dead, gone or out of
// reach, or its owner gives it another order
func (b *Bot) fightBack(w *level.World, p *player.Player) {
	resume := b.Task
	if resume.Kind == "fight" && b.resume != nil {
		resume = *b.resume
	}
	b.setTask(BotTask{Kind: "fight", Slot: int(p.GetEntityId())})
	if resume.Kind == "mine" || resume.Kind == "build" || resume.Kind == "area" {
		b.resume = &resume
	}
	b.event("%s hit it: fighting back", p.Username)
}

// doFight: walk up to the target and keep hitting it, and the monsters near it; then back to the old job
func (b *Bot) doFight(w *level.World) {
	pl := b.pl
	f := foeOf(w, int32(b.Task.Slot))
	if f.none() || !f.alive(pl.Dimension) || distFoe(pl, f) > botFightGive {
		if next := b.nearestFoe(w, botFightNear); next != nil { // the next one around
			b.Task.Slot = int(next.EntityId)
			b.clearNav()
			return
		}
		why := "Fight over"
		if !f.none() && f.alive(pl.Dimension) {
			why = fmt.Sprintf("%s got away", strings.ToUpper(f.called()[:1])+f.called()[1:])
		}
		b.event("%s", why)
		resume := b.resume
		b.setTask(BotTask{})
		if resume != nil {
			b.setTask(*resume)
		}
		return
	}
	fx, fy, fz := f.pos()
	b.status = "Fighting " + f.called()
	if b.bowReady() {
		b.status = fmt.Sprintf("Shooting at %s (%d arrows)", f.called(), b.bagCount(constants.Arrow.Value))
	}
	if Bots.tick-b.swungAt >= botSwingTicks {
		if b.attack(w, f) { // a shot, or a hit within reach
			b.clearNav()
			return
		}
		if o := b.inReach(w, false); o != nil { // one that came close on the way
			b.attack(w, foe{m: o})
		}
	}
	if distFoe(pl, f) <= botReach-0.3 || b.canShoot(w, f) { // close enough to hit, or to shoot: it stays put
		b.anim = "fight"
		b.lookAt(fx, fy+1, fz)
		return
	}
	at := BlockPos{int32(math.Floor(fx)), int32(math.Floor(fy + 0.01)), int32(math.Floor(fz))}
	if abs32(at.X-b.Task.Goal.X)+abs32(at.Z-b.Task.Goal.Z)+abs32(at.Y-b.Task.Goal.Y) >= 2 && !b.stepping {
		b.Task.Goal = at // it moved: a new way there
		b.clearNav()
	}
	near, dy := botReach-0.7, 2.0
	if b.bowReady() && distFoe(pl, f) > botBowRange { // out of range: near enough to shoot (out of sight: all the way)
		near, dy = botBowStand, 6
	}
	close := func(p BlockPos) bool {
		return math.Hypot(float64(p.X)+0.5-fx, float64(p.Z)+0.5-fz) <= near && math.Abs(float64(p.Y)-fy) <= dy
	}
	if b.walkTo(w, close, at) == navFailed {
		b.Task.Done++
		if b.Task.Done > 3 {
			b.event("Couldn't get to %s", f.called())
			b.Task.Slot = -1 // the next one around, or done
		}
	}
}

// realtimeView: the mob it's after and the monsters close by that are after it (or within reach), with their health;
// nil when there are none
func (b *Bot) realtimeView(w *level.World) *CombatView {
	if b.pl == nil { // not out
		return nil
	}
	pl := b.pl
	me := pl.GetEntityId()
	v := &CombatView{Realtime: true, Enemies: []EnemyView{}, Log: []string{}}
	add := func(f foe, target bool) {
		name := f.called()
		if f.m != nil {
			name = mobName(f.m)
		}
		hp, most := f.hp()
		v.Enemies = append(v.Enemies, EnemyView{Id: f.id(), Name: name, HP: hp, Max: most,
			Dist: math.Round(distFoe(pl, f)*10) / 10, Turn: target})
	}
	near := botFightNear
	if b.bowReady() {
		near = botBowRange
	}
	var target *entities.Mob
	hasTarget := false
	if b.Task.Kind == "fight" {
		if f := foeOf(w, int32(b.Task.Slot)); !f.none() && f.alive(pl.Dimension) {
			target, hasTarget = f.m, true
			add(f, true)
		}
	}
	for _, e := range w.Entities {
		m, ok := e.(*entities.Mob)
		if !ok || m == target || m.HP <= 0 || m.Dimension != pl.Dimension {
			continue
		}
		d := distTo(pl, m)
		if d <= botReach && isHostile(m) || d <= near && m.TargetId == me {
			add(foe{m: m}, false)
		}
	}
	if len(v.Enemies) == 0 {
		return nil
	}
	if len(v.Enemies) > 1 { // the target first, then the closest
		rest := v.Enemies[1:]
		if !hasTarget {
			rest = v.Enemies
		}
		sort.Slice(rest, func(i, j int) bool { return rest[i].Dist < rest[j].Dist })
	}
	if len(v.Enemies) > 6 {
		v.Enemies = v.Enemies[:6]
	}
	return v
}

// hitMob: dmg to t from the bot (a swing or an arrow), with knockback; it then goes after the bot
func (b *Bot) hitMob(w *level.World, t *entities.Mob, dmg int16) {
	if t.HP <= 0 {
		return
	}
	if _, fresh := t.Hurt(w, dmg); fresh {
		packethandler.Knockback(w, b.pl, t)
	}
	t.SetTargetForced(b.pl.GetEntityId())
	if t.HP <= 0 {
		b.Stats.Kills++
		b.event("Beat the %s", mobName(t))
	}
}

// hitFoe: dmg to f from the bot; a player is hurt as by another player's hit
func (b *Bot) hitFoe(w *level.World, f foe, dmg int16) {
	if f.m != nil {
		b.hitMob(w, f.m, dmg)
		return
	}
	if f.p == nil || f.p.HP <= 0 {
		return
	}
	packethandler.HurtPlayer(w, f.p, b.pl, dmg)
	packethandler.Knockback(w, b.pl, f.p)
	if f.p.HP <= 0 {
		b.Stats.Kills++
		b.event("Beat %s", f.p.Username)
	}
}

// bowReady: it holds a bow and has arrows (in the bag or hotbar); a bow without arrows is just a stick to hit with
func (b *Bot) bowReady() bool {
	return b.pl.Inventory.Items[b.pl.HotbarSlot].TypeId == constants.Bow.Value && b.bagCount(constants.Arrow.Value) > 0
}

// clearShot: nothing solid between its eyes and f's middle
func (b *Bot) clearShot(w *level.World, f foe) bool {
	pl := b.pl
	mx, my, mz := f.pos()
	fx, fy, fz := pl.X, pl.Y+packethandler.PlayerEyeHeight, pl.Z
	dx, dy, dz := mx-fx, my+0.9-fy, mz-fz
	steps := int(math.Sqrt(dx*dx+dy*dy+dz*dz) / 0.25)
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		p := BlockPos{int32(math.Floor(fx + dx*t)), int32(math.Floor(fy + dy*t)), int32(math.Floor(fz + dz*t))}
		if bl := blockAt(w, p, pl.Dimension); !entities.HasNoCollision(bl) && !bl.IsFluid() {
			return false
		}
	}
	return true
}

// canShoot: a bow and arrows, f within range and in sight
func (b *Bot) canShoot(w *level.World, f foe) bool {
	return b.bowReady() && distFoe(b.pl, f) <= botBowRange && b.clearShot(w, f)
}

// shoot an arrow at m: it uses one up, the arrow flies straight there and hits when it arrives (a bot doesn't miss)
func (b *Bot) shoot(w *level.World, f foe) {
	pl := b.pl
	b.swungAt = Bots.tick
	mx, my, mz := f.pos()
	b.lookAt(mx, my+0.9, mz)
	b.anim = "fight"
	b.takeFromBag(constants.Arrow.Value, 1)
	// a real arrow, as a player's bow shoots, but full strength and without spread, aimed where the foe will be
	// when it gets there (its drift on the way, and the drop over the flight)
	a := entities.NewArrow(w.NextEntityId(), pl, pl.X, pl.Y+packethandler.PlayerEyeHeight, pl.Z, pl.Yaw, pl.Pitch, pl.Dimension)
	if f.m != nil {
		t := distFoe(pl, f) / botArrowSpeed
		mx, mz = mx+f.m.Vx*t, mz+f.m.Vz*t
	}
	dx, dy, dz := mx-a.X, my+0.9-a.Y, mz-a.Z
	t := math.Sqrt(dx*dx+dy*dy+dz*dz) / botArrowSpeed
	a.SetHeading(dx, dy+botArrowDrop*t*t/2, dz, botArrowSpeed, 0)
	w.AddEntity(a)
	b.shots = append(b.shots, botShot{mob: f.id(), name: f.called(), arrow: a})
	if b.Task.Kind == "fight" {
		b.status = fmt.Sprintf("Shooting at %s (%d arrows)", f.called(), b.bagCount(constants.Arrow.Value))
	}
	if b.bagCount(constants.Arrow.Value) == 0 {
		b.event("Out of arrows: it hits with the bow now")
	}
}

// landShots: its arrows that hit: the server's arrow did the damage; a kill counts as the bot's
func (b *Bot) landShots(w *level.World) {
	keep := b.shots[:0]
	for _, s := range b.shots {
		if s.arrow.HitId == 0 && !s.arrow.Dead && !s.arrow.InGround { // still flying
			keep = append(keep, s)
			continue
		}
		if s.arrow.HitId != s.mob {
			continue
		}
		if f := foeOf(w, s.mob); f.none() || !f.alive(b.pl.Dimension) {
			b.Stats.Kills++
			b.event("Beat %s", s.name)
		}
	}
	b.shots = keep
}

// attack: shoot f if it can, else hit it if it's within reach. true: it did either.
func (b *Bot) attack(w *level.World, f foe) bool {
	if b.canShoot(w, f) {
		b.shoot(w, f)
		return true
	}
	if distFoe(b.pl, f) <= botReach {
		b.swing(w, f)
		return true
	}
	return false
}

// comingFor: the closest monster in bow range and in sight that's after the bot
func (b *Bot) comingFor(w *level.World) *entities.Mob {
	var best *entities.Mob
	bd := botBowRange
	me := b.pl.GetEntityId()
	for _, e := range w.Entities {
		m, ok := e.(*entities.Mob)
		if !ok || m.HP <= 0 || m.Dimension != b.pl.Dimension || m.TargetId != me || !isHostile(m) {
			continue
		}
		if d := distTo(b.pl, m); d < bd && b.clearShot(w, foe{m: m}) {
			best, bd = m, d
		}
	}
	return best
}

// whyNoBow: why it won't shoot although it has a bow ("" when it will, or has no bow)
func (b *Bot) whyNoBow() string {
	held := b.pl.Inventory.Items[b.pl.HotbarSlot].TypeId
	arrows := b.bagCount(constants.Arrow.Value)
	switch {
	case held == constants.Bow.Value && arrows == 0:
		return "no arrows: it hits with the bow"
	case held != constants.Bow.Value && b.bagCount(constants.Bow.Value) > 0:
		what := "nothing"
		if held != -1 {
			what = itemName(held, 0)
		}
		if arrows == 0 {
			return "it has a bow but no arrows"
		}
		return "it holds " + what + ", not its bow: Hold the bow to shoot"
	}
	return ""
}

// ---------------------------------------------------------------- (from the old combat.go)

func mobName(m *entities.Mob) string { return m.GetName() }

func distTo(p *player.Player, m *entities.Mob) float64 {
	dx, dy, dz := m.X-p.X, m.Y-p.Y, m.Z-p.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

type CombatView struct {
	Turn     string      `json:"turn"` // "you" (the bot) or the mob whose turn it is
	YourTurn bool        `json:"yourTurn"`
	Waiting  bool        `json:"waiting"` // it's waiting for your choice
	Left     float64     `json:"left"`    // seconds left to choose
	Total    float64     `json:"total"`   // seconds there are to choose
	Chosen   string      `json:"chosen,omitempty"`
	Enemies  []EnemyView `json:"enemies"`
	Log      []string    `json:"log"`
	Over     bool        `json:"over,omitempty"`
	Realtime bool        `json:"realtime,omitempty"` // no turns: the mobs it's fighting or that are after it
}

type EnemyView struct {
	Id   int32   `json:"id"`
	Name string  `json:"name"`
	HP   int16   `json:"hp"`
	Max  int16   `json:"max"`
	Dist float64 `json:"dist"`
	Turn bool    `json:"turn"`
}
