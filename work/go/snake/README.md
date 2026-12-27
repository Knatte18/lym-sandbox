# Snake

A classic Snake game in a window of its own, for a Linux desktop with X11 or XWayland.
It needs Go and `make`; `game/go.mod` names the Go version.

## Start the game

```sh
make run
```

Run it in `snake/`, or from elsewhere with `make -C snake run`.
The snake waits, looking right, until you press a direction key other than Left or A.

To start it from the desktop's menu instead, add it there:

```sh
make install-menu
```

This builds the game and writes one file, `applications/snake.desktop` under `XDG_DATA_HOME`,
or under `~/.local/share` when that is unset.
The entry starts the game of this checkout, with its config and its high scores, and shows errors in a window.
Run it again after you have moved the checkout; it replaces an entry that another checkout wrote.
`make uninstall-menu` removes the entry of this checkout.
Both leave a `snake.desktop` that is not this project's as it is, and stop with an error.

## Keys

| Key | What it does |
| --- | --- |
| Arrow keys or W, A, S, D | Steer the snake; all but Left and A also start a waiting game |
| Space | Pause, and go on again |
| Enter | Start a new game, at any time |
| Esc | Quit |

Two quick turns are both kept and made on the next two steps.
The game goes on when its window loses focus.

## Rules

- Each piece of food adds one cell to the snake and one point to the score, and makes the snake faster.
- The game ends when the snake hits a wall or itself.
- You win when the snake fills the board.

## High scores

The window shows the high score of the present board size and speeds.
Each combination of the five config values below has its own.

The game keeps them in `scores.json` in `snake/`, which git ignores.
It saves when a game ends, and when a game with a new high score is restarted or quit.
With two games open at once, the last one to save wins.
To keep them in another file, name it with `--scores`:

```sh
make run ARGS="--scores /path/to/scores.json"
```

When `scores.json` cannot be read, the game renames it to `scores.json.unreadable-1`, or the next free number,
starts without high scores and says so in the window.
A file named with `--scores` that cannot be read stops the start and is left as it is.
When a save fails, the game goes on and says so in the window.
When the save on quitting fails, the message goes to standard error and the exit code is 1.

## Config

The game reads two files in `snake/` when it starts:

- `config.toml` holds the values that are committed.
- `config.local.toml` holds your own values.
  Git ignores it, it may be missing, and each value in it replaces the one in `config.toml`.

| Key | Meaning | Allowed | Default |
| --- | --- | --- | --- |
| `width` | Cells across the board | a whole number from 5 to 100 | 20 |
| `height` | Cells down the board | a whole number from 5 to 100 | 20 |
| `start_speed` | Steps per second at the start | 1 to 30 | 8 |
| `top_speed` | Highest number of steps per second | 1 to 30, no lower than `start_speed` | 16 |
| `speed_growth` | Steps per second added for each piece of food | 0 or more | 0.2 |

A key that neither file sets has its default.
The window opens larger for a large board, as far as the screen has room for it.
For a larger board and a slower start, write this in `config.local.toml`:

```toml
width = 30
start_speed = 5
```

To read one other file in place of both, name it with `--config`:

```sh
make run ARGS="--config /path/to/other.toml"
```

When a value is not allowed, the game does not start, and the terminal shows the file, the key, the value and what is allowed.
With `--error-window`, a window shows that message too, like every other error that stops the start,
and a failed save of the high scores on quitting.
The exception is an error that the game's own window ends with, or fails to open with:
it goes to standard error only, with a nonzero exit code.
The menu entry starts the game with that flag.

## Test the game

| Command | What it does |
| --- | --- |
| `make play` | Plays 20 whole games, checks each step and its time against the rules, and prints a report |
| `make keys` | Checks every key |

Both use the real game window, on a hidden screen: nothing shows on your own.
That needs KWin, KDE's window manager.
Put `SHOW=1` after either to watch the window on your own screen, where it must stay visible:

```sh
make play SHOW=1
```

`make play` takes about a quarter of an hour.
It reads `config.toml` alone and keeps its high scores in a temporary file, so it never touches your own.
`ARGS` gives it other values:

| Argument | Meaning |
| --- | --- |
| `-games 1` | How many games to play |
| `-config <path>` | The only config file to read |
| `-scores <path>` | The score file to use |
| `-frame <moment>=<path>` | A new PNG file for a picture of the window; may be repeated |

The moments are `start`, before any play; `step`, halfway between two steps; `pause`; and `death`.

```sh
make play ARGS="-games 1 -frame step=/tmp/snake.png"
```

It fails on a broken rule, a crash, a lost connection, a game that stops moving
or a window that draws too few frames to judge the game by.

The tests of the code itself need no screen: run `go test ./...` in `game/` and in `player/`.

## Let a program play

With `--control` the game opens a Unix socket, through which one program at a time can read the game and steer it:

```sh
make run ARGS="--control /tmp/snake.socket --scores /tmp/snake-scores.json"
```

`--scores` must name another file than `scores.json` in `snake/`, so that such a game never touches your own high scores.
Only your own user can connect.
A second program waits until the first has left.

Each message is one JSON object on a line of its own.
The program can send these:

| Message | What it does |
| --- | --- |
| `{"type": "turn", "direction": "up"}` | Turns the snake `up`, `down`, `left` or `right`, as a direction key does |
| `{"type": "pause"}` | Pauses a running game |
| `{"type": "resume"}` | Lets a paused game go on |
| `{"type": "new_game"}` | Starts a new game, at any time |
| `{"type": "frame"}` | Asks for the last drawn frame as a picture |
| `{"type": "quit"}` | Quits |

The game sends its state when the program connects, after each step, after each change of status, for each new game
and once a second:

| Field | Meaning |
| --- | --- |
| `type` | `state` |
| `step` | Steps taken in this game, the one that ended it included |
| `status` | `waiting`, `running`, `paused`, `over` or `won` |
| `death` | `wall` or `body` in a game that is over; left out in any other |
| `board` | The rows from the top, each a list of its cells from the left: `empty`, `body`, `head` or `food` |
| `snake` | The snake's cells from the head to the tail, each with `x` and `y` counted from 0 at the top left |
| `direction` | The direction of the last step: `up`, `down`, `left` or `right` |
| `turns` | The turns that wait for the next steps, the next one first |
| `config` | The config values in use, by their names in the config file |
| `speed` | Steps per second of the next step |
| `score`, `high_score` | The score, and the high score of this board size and these speeds |
| `frames_per_second` | Frames drawn in the last whole second, and 0 before the first has passed |

After the step that ends a game, `snake` holds the cells from before that step.

The answer to `frame` is `{"type": "frame", "png": "<the PNG picture in base64>"}`; states may come before it.
When the picture cannot be made, the answer is an error message instead.
The game writes no file for it.

A message the game cannot read changes nothing and gets the answer `{"type": "error", "error": "<what is wrong>"}`.
The game never waits for the program, and ends the connection when the program reads too slowly.
Asking for many pictures at once can count as that, since each waits its turn in the same queue as the states.

The game replaces a socket that an earlier game left behind.
It does not start when another program answers on the socket, or when the path names a file that is not a socket.
