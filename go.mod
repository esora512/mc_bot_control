module github.com/esora512/mc_bot_control

go 1.25.0

require github.com/leNicDev/retromc v0.0.0

require golang.org/x/text v0.3.5 // indirect

// a retromc checkout next to this one (see README)
replace github.com/leNicDev/retromc => ../retromc
