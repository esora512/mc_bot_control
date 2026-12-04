// Calls through Betrock++'s addon API (cgo can't call C function pointers itself)
#ifndef BOTS_API_H
#define BOTS_API_H
#include "addon_api.h"
#include <stdlib.h>

extern const bp_api* botsApi;

static inline void bpLog(const char* m) { botsApi->log.info(botsApi, m); }
static inline int bpPlayerCount(void) { return botsApi->server.getPlayerCount(botsApi); }
static inline bp_player* bpPlayerAt(int i) { return botsApi->server.getPlayerAt(botsApi, i); }
static inline bp_world* bpWorld(int dim) { return botsApi->server.getWorld(botsApi, dim); }
static inline bp_player* bpAddPlayer(const char* name) { return botsApi->server.addPlayer(botsApi, name); }

static inline void bpSendMessage(bp_player* p, const char* m) { botsApi->player.sendMessage(p, m); }
static inline const char* bpUsername(bp_player* p) { return botsApi->player.getUsername(p); }
static inline bp_entity* bpPlayerEntity(bp_player* p) { return botsApi->player.getEntity(p); }
static inline bool bpGetSlot(bp_player* p, int i, bp_item_stack* out) { return botsApi->player.getSlot(p, i, out); }
static inline void bpSetSlot(bp_player* p, int i, bp_item_stack it) { botsApi->player.setSlot(p, i, it); }
static inline int bpHeldSlot(bp_player* p) { return botsApi->player.getHeldSlot(p); }
static inline bool bpDropItem(bp_player* p, bp_item_stack it) { return botsApi->player.dropItem(p, it); }
static inline void bpKick(bp_player* p, const char* why) { botsApi->player.kick(botsApi, p, why); }
static inline bool bpMove(bp_player* p, double x, double y, double z, float yaw, float pitch) { return botsApi->player.move(p, (bp_vec3){x, y, z}, yaw, pitch, true); }
static inline bool bpDig(bp_player* p, int x, int y, int z, int face, int status) { return botsApi->player.dig(p, (bp_block_pos){x, y, z}, face, status); }
static inline bool bpUse(bp_player* p, int x, int y, int z, int face) { return botsApi->player.use(p, (bp_block_pos){x, y, z}, face); }
static inline bool bpAttack(bp_player* p, bp_entity* e) { return botsApi->player.attack(p, e); }
static inline bool bpSwing(bp_player* p) { return botsApi->player.swing(p); }
static inline bool bpSetHeldSlot(bp_player* p, int i) { return botsApi->player.setHeldSlot(p, i); }
static inline bool bpRespawn(bp_player* p) { return botsApi->player.respawn(p); }
static inline bool bpLeaveBed(bp_player* p) { return botsApi->player.leaveBed(p); }
static inline bool bpIsSleeping(bp_player* p) { return botsApi->player.isSleeping(p); }

static inline bp_vec3 bpPosition(bp_entity* e) { return botsApi->entity.getPosition(e); }
static inline void bpSetPosition(bp_entity* e, bp_vec3 v) { botsApi->entity.setPosition(e, v); }
static inline bp_world* bpEntityWorld(bp_entity* e) { return botsApi->entity.getWorld(e); }
static inline bp_player* bpToPlayer(bp_entity* e) { return botsApi->entity.toPlayer(e); }
static inline int32_t bpId(bp_entity* e) { return botsApi->entity.getId(e); }
static inline bp_entity_type bpType(bp_entity* e) { return botsApi->entity.getType(e); }
static inline bp_vec3 bpVelocity(bp_entity* e) { return botsApi->entity.getVelocity(e); }
static inline int bpHealth(bp_entity* e) { return botsApi->entity.getHealth(e); }
static inline void bpSetHealth(bp_entity* e, int h) { botsApi->entity.setHealth(e, h); }
static inline bool bpDamage(bp_entity* e, bp_entity* by, int n, bp_damage_type t) { return botsApi->entity.damage(e, by, n, t); }
static inline bp_entity* bpTarget(bp_entity* e) { return botsApi->entity.getTarget(e); }
static inline bool bpItem(bp_entity* e, bp_item_stack* out) { return botsApi->entity.getItem(e, out); }

static inline bp_block bpGetBlock(bp_world* w, int x, int y, int z) { return botsApi->world.getBlock(w, (bp_block_pos){x, y, z}); }
static inline int bpDimension(bp_world* w) { return botsApi->world.getDimension(w); }
static inline int64_t bpTime(bp_world* w) { return botsApi->world.getTime(w); }
static inline bool bpChunkLoaded(bp_world* w, int cx, int cz) { return botsApi->world.isChunkLoaded(w, cx, cz); }
static inline uint8_t bpLight(bp_world* w, int x, int y, int z) { return botsApi->world.getLight(w, (bp_block_pos){x, y, z}); }
static inline int bpEntities(bp_world* w, bp_entity** out, int max) { return botsApi->world.getEntities(w, out, max); }
static inline bp_entity* bpEntityById(bp_world* w, int32_t id) { return botsApi->world.getEntityById(w, id); }
static inline bool bpContainerSlot(bp_world* w, int x, int y, int z, int i, bp_item_stack* out) { return botsApi->world.getContainerSlot(w, (bp_block_pos){x, y, z}, i, out); }
static inline bool bpSetContainerSlot(bp_world* w, int x, int y, int z, int i, bp_item_stack it) { return botsApi->world.setContainerSlot(w, (bp_block_pos){x, y, z}, i, it); }

static inline bp_entity* bpExecutor(const bp_cmd_action_ctx* c) { return botsApi->cmd.getActionExecutor(c); }
static inline const char* bpStringArg(const bp_cmd_action_ctx* c, const char* name) {
	const char* s = NULL;
	return botsApi->cmd.getStringArg(c, name, &s) ? s : NULL;
}
static inline void bpFeedback(const bp_cmd_action_ctx* c, const char* m) { botsApi->cmd.sendActionFeedback(c, m); }
void bpRegisterCommand(const char* name, const char* description, bool op, int id);
#endif
