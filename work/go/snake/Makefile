# Commands to build, start, install and check Snake.
#
#   make build                   build every program into bin/
#   make run                     start the game on the screen this is started on
#   make install-menu            build the game and add it to the desktop's menu
#   make uninstall-menu          remove it from the menu again
#   make hidden RUN="<command>"  run one shell command on a hidden screen of its own
#   make play                    play 20 whole games on a hidden screen, check each and report
#   make keys                    check every key of the game on a hidden screen
#
# SHOW=1 lets make play and make keys open their window on your own screen instead, where it must stay visible.
# ARGS="<arguments>" gives make run arguments for the game, such as ARGS="--config other.toml",
# and make play arguments for the player, such as ARGS="-games 1".
# LIMIT=<duration>, such as LIMIT=5m, sets how long a hidden screen may last.
# XDG_DATA_HOME says where the menu entry goes, ~/.local/share when it is unset.
# Write a dollar sign in RUN as $$.

LIMIT ?= 40m

programs := bin/snake bin/hidden-screen bin/send-keys bin/check-keys bin/play bin/menu-entry
game_sources := $(shell find game -name '*.go') game/go.mod game/go.sum
player_sources := $(shell find player -name '*.go') player/go.mod player/go.sum

# The rename lets a program be replaced while another run starts or uses it.
define build_program
@mkdir -p bin
CGO_ENABLED=0 go -C $(1) build -o ../$@.$$$$ $(2) && mv $@.$$$$ $@
endef

.PHONY: build run install-menu uninstall-menu hidden play keys

build: $(programs)

bin/snake: $(game_sources)
	$(call build_program,game,.)

bin/%: $(player_sources)
	$(call build_program,player,./cmd/$*)

run: bin/snake
	@SNAKE_START=1 bin/snake $(ARGS)

install-menu: bin/snake bin/menu-entry
	@bin/menu-entry install

uninstall-menu: bin/menu-entry
	@bin/menu-entry uninstall

hidden: bin/hidden-screen
	@test -n "$$RUN" || { echo 'usage: make hidden RUN="<command>"' >&2; exit 2; }
	@bin/hidden-screen -limit "$(LIMIT)" sh -c "$$RUN"

ifeq ($(SHOW),1)
play: bin/snake bin/play
	@SNAKE_START=1 bin/play $(ARGS)

keys: bin/snake bin/check-keys
	@SNAKE_START=1 bin/check-keys
else
play: bin/snake bin/play bin/hidden-screen
	@bin/hidden-screen -limit "$(LIMIT)" bin/play $(ARGS)

keys: bin/snake bin/check-keys bin/hidden-screen
	@bin/hidden-screen -limit "$(LIMIT)" bin/check-keys
endif
