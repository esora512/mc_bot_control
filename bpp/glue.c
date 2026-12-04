#include "api.h"
#include "_cgo_export.h"

const bp_api* botsApi;

static void onLoad(const bp_api* api) { goLoad(); }
static void onUnload(const bp_api* api) { goUnload(); }
static void onTick(const bp_api* api, const bp_server_tick_event* e) { goTick(); }
static void onJoin(const bp_api* api, const bp_player_join_event* e) { goJoin(e->player, 1); }
static void onLeave(const bp_api* api, const bp_player_leave_event* e) { goJoin(e->player, 0); }
static void onChat(const bp_api* api, bp_player_chat_event* e) { goChat(e->player, (char*)e->message); }
static void onDamage(const bp_api* api, bp_entity_damage_event* e) { goDamage(e->entity, e->attacker, e->amount, e->type); }

static void onCommand(const bp_api* api, const bp_cmd_action_ctx* ctx, void* id) { goCommand((bp_cmd_action_ctx*)ctx, (int)(intptr_t)id); }

// /name, and /name <args...>
void bpRegisterCommand(const char* name, const char* description, bool op, int id) {
	bp_cmd_node* root = botsApi->cmd.makeNode(name, BP_CMD_LITERAL);
	bp_cmd_node* args = botsApi->cmd.makeNode("args", BP_CMD_GREEDY_STRING);
	botsApi->cmd.addChild(root, args);
	botsApi->cmd.setAction(botsApi, root, onCommand, (void*)(intptr_t)id);
	botsApi->cmd.setAction(botsApi, args, onCommand, (void*)(intptr_t)id);
	botsApi->cmd.setDescription(root, description);
	if (op)
		botsApi->cmd.requireOperator(root);
	botsApi->cmd.registerCommand(botsApi, root);
}

bp_addon_info bp_addon(const bp_api* api) {
	botsApi = api;
	return (bp_addon_info){
		.id = "mc_bot_control",
		.name = "Bots",
		.version = "1.0",
		.min_api_version = 7,
		.events = {
			.playerJoin = onJoin,
			.playerLeave = onLeave,
			.playerChat = onChat,
			.entityDamage = onDamage,
			.serverTick = onTick,
			.addonLoad = onLoad,
			.addonUnload = onUnload,
		},
	};
}
