# PDX Flag Builder

A tool for building flags for Victoria 3, Europa Universalis 5 and Crusader
Kings 3. It reads the
coats of arms, patterns and emblems of the game and of your mods, draws a flag
exactly as its script describes it, and lets you edit it and save it back to the
game's script files.

It runs on Windows, Linux and macOS.

## Usage

### Installation

Download the zip for your system from the
[releases page](https://github.com/kaiser-chris/pdx-flag-builder/releases),
extract it anywhere and run `pdx-flag-builder`. On a Mac, see
[On a Mac](#on-a-mac) first.

On Linux the tool needs a distribution with glibc 2.38 or newer, such as Ubuntu
24.04, Debian 13 or Fedora 39, and its file dialogs need `zenity` or `kdialog`,
one of which most desktops already have.

#### On a Mac

The download holds **PDX Flag Builder**, one application for Apple silicon and
Intel Macs with macOS 12 or later. Move it into your Applications folder.

It is not signed with an Apple developer account, so macOS refuses to open it
the first time. Open it once, close the message, then go to **System Settings >
Privacy & Security** and click **Open Anyway**.

Shortcuts use `Cmd` where this page says `Ctrl`, and `Option` where it says
`Alt`. The delete key of a Mac deletes layers and placements.

**Save To File...** always asks whether to replace a file that exists, since
that is how the file dialog of a Mac works. The rest of the file is kept all the
same.

### Setup

The tool reads its flags and textures from the game and from your mods:

1. Open **Settings** (`Ctrl+,`).
2. Click **Add Folder** and then **Browse...**, and pick the game's `game` folder
   or the root folder of a mod.
3. Add as many folders as you like. A folder further down the list overrides
   the ones above it, the way a mod overrides the game.
4. Click **Save**.

### Finding a flag

**Databases → Flag Database** lists every coat of arms that was found, with a
preview. **Databases → Texture Database** lists the patterns and emblems. Type
into the search box to narrow a list down, and click a column header to sort it.
For Crusader Kings 3, a **Category** list narrows the emblems down to one of the
categories of the game's coat of arms designer, in the texture database and when
choosing an emblem. It starts on **All Categories**, which lists everything,
and offers every category the folders' `gfx/coat_of_arms/colored_emblems` files
name, a mod's own included, written as its words: `crosses_and_knots` is
Crosses And Knots. **No Category** lists what the files give no category. An
emblem the game hides from its designer is listed all the same.

Click a flag to open it. **File → New Flag** starts from an empty one.

The folders are read when the tool starts and whenever the settings are saved.
**Databases → Reload** reads them again, for files that changed since: a mod
edited by hand, or written by another tool.

### Editing

The **Layers** panel lists the coat of arms and its layers. Click one to edit it
in the **Selected Layer** panel:

- The coat of arms has its name, its pattern and its colours.
- A coloured emblem has its texture, its colours, a mask that limits it to one
  colour of the pattern, and its placements: position, scale and rotation.
- A textured emblem is drawn in the colours of its own texture, so it has no
  colours of its own, but it can be masked like any other emblem.
- A sub flag draws another coat of arms, with an offset and a scale. The
  colours you give it are handed to that coat of arms in place of its own, so
  the same one can be drawn in the colours of whichever flag it is part of.

Add layers with **Add Layer**, or straight from the texture database with
**Add as Layer** and **Set as Pattern**, or from the flag database with
**Add as Sub Flag**. A new layer goes in front of the selected one.

#### Layers

The layer list works like an image editor's. The layer in front is at the top,
and the coat of arms itself, its pattern and colours, is the **Background**
row at the bottom, always at the back.

- **Hide and show** a layer with the eye beside it. A hidden layer is not drawn
  in the preview, the thumbnails or the exported image, and the game does not
  draw it either.
- **Group** layers into folders with the folder button or **Ctrl+G**. A group
  folds away with its arrow, and hiding the group hides everything in it.
- **Name** a layer or a group by double-clicking it or pressing **F2**. An
  unnamed layer is listed under what it draws.
- **Restack** layers by dragging them. Drop on the upper half of a row to put
  them in front of it, on the lower half to put them behind it, and on the
  middle of a group to put them into it.
- **Select** several layers with **Ctrl**-click and **Shift**-click.
- **Placements** of a layer are listed under it, and fold away with the arrow
  at the end of its row. Click one to work it on its own on the flag, name it
  by double-clicking it or pressing **F2**, and remove it with **Delete**. An
  unnamed placement is listed by its number.
- **Copy and paste** layers and whole groups, within a flag or into another
  one, also between two windows of the tool. Pasting a layer that takes its
  colours from its flag into a different flag asks whether it takes the new
  flag's colours or keeps the ones it had. Copied layers are put on the
  clipboard as script, which pastes straight into a coat of arms file, and
  layers or a whole coat of arms copied out of a file paste as layers.

Right-click a layer for every command, or use the **Layer** menu:

| Keys                      | Effect                                    |
|---------------------------|-------------------------------------------|
| **Ctrl+C** / **Ctrl+X**   | Copy / cut the selected layers            |
| **Ctrl+V**                | Paste in front of the selection           |
| **Ctrl+Shift+V**          | Paste into the selected group             |
| **Ctrl+J**                | Duplicate                                 |
| **Ctrl+G**                | Group the selection                       |
| **Ctrl+Shift+G**          | Ungroup                                   |
| **Ctrl+]** / **Ctrl+[**   | Bring forward / send backward             |
| **F2**                    | Rename                                    |
| **Delete**                | Delete                                    |

Names of layers and placements, groups and hidden layers are saved as comments in the coat of arms
file, which the games skip, so a flag saved with them still loads as it did:

```
TST_example = {
	pattern = "pattern_solid.tga"

	textured_emblem = { # layer "Gold border"
		texture = "te_border.dds"
	}

	# group "Crest" {
	colored_emblem = { # layer "Shield"
		texture = "ce_shield.dds"
		instance = { # instance "Left"
			position = { 0.25 0.5 }
			scale = { 0.5 0.5 }
		}
	}
	# colored_emblem = { # layer "Crown"
	# 	texture = "ce_crown.dds"
	# }
	# } group "Crest"
}
```

A hidden layer is commented out whole. The comments can be edited by hand;
mistakes in them, such as a missing quote or a group that is never closed, are
repaired as the file is read and listed with the folders' other problems.

Number fields are changed by dragging across them. Double-click one to type a
number instead. Hold **Shift** while dragging for bigger steps, **Alt** for
finer ones.

#### Working placements on the flag

The selected placements have a box on the flag: every placement of the
selected layers, or the placements selected on their own in the layer list.
Click a placement on the flag to select it, with **Ctrl** to add it to the
selection, and click where there is none, on the flag or beside it, to select
nothing. Dragging from outside the boxes moves what is selected rather than
what is under the pointer, which is how a placement lying under another is
moved; with nothing selected, it moves what is under the pointer.

| Mouse                                        | Effect                                                  |
|----------------------------------------------|---------------------------------------------------------|
| Drag inside a box                            | Move                                                    |
| Drag a dot on the left or right side         | Stretch across, with the opposite side held             |
| Drag a dot on the top or bottom              | Stretch up and down, with the opposite side held        |
| Drag a corner                                | Stretch both ways, with the opposite corner held        |
| **Shift** + drag a dot                       | Stretch keeping the proportions                         |
| **Alt** + drag a dot                         | Stretch about the middle, which is held instead         |
| **Shift** + **Alt** + drag a dot             | Both                                                    |
| Drag just outside a dot                      | Turn it about its middle                                |
| **Shift** + turn                             | Turn in steps of fifteen degrees                        |

With several placements selected, they move together, are stretched by the
same share as the one whose dot is dragged, and turn by as much. A layer
without a placement of its own is drawn at the default one, which covers the
whole flag, and so does its box: working it writes that placement out.

To move a placement with the keyboard, click the flag and use the arrow keys:

| Keys                       | Effect                      |
|----------------------------|-----------------------------|
| Arrow keys                 | Move the selected placement |
| **Ctrl** + arrow keys      | Scale it                    |
| **Alt** + left and right   | Turn it                     |
| **Shift** with any of them | Ten times bigger steps      |

**Ctrl+Z** undoes and **Ctrl+Y** redoes.

### Seeing it as the game will

**Preview → Victoria 3** and **Preview → Europa Universalis 5** open the flag
the way each game shows a country's: as the cloth it hangs one on, and at each
of the sizes it draws a flat one at.

Victoria 3 draws a flag at 96 x 64 down to 27 x 18 and frames it from outside
with the border of the country's rank, which **Rank Border** chooses. Europa
Universalis 5 draws it at 180 x 120 down to 22 x 14, frames it from the
outside in, and has a round flag cut to a mask. Both shade every flag with a
picture they multiply over it, and both hang one on the same waving cloth.

All of that is read from the games' own files, so a set of folders with only
mods in it shows the flags on their own, and the window says which files it
did not find and where they belong.

Crusader Kings 3 draws a coat of arms square rather than as a flag, so a set
of folders of that game shows every coat of arms square: in the editor, the
lists and the exported image. Its folders are told apart by the folders only it
has, such as `common/landed_titles`, or for a mod by its `descriptor.mod`.
**Preview → Crusader Kings 3** shows it the way the game frames a realm's or a
title's coat of arms, at every size from 115 down to 28. Choose the **Shield**:
the shape of a government, read from the folders' `common/governments` with
where each one places the coat of arms in it, or the shield of a title. Choose
the **Tier**, from barony to hegemony, for the crown and the bar on the shield,
and what sits **On Top**: the crown, or the badge of a merchant, landless
adventurer, mercenary, holy order, ecclesiastic or cardinal. Nothing is guessed
from the coat of arms: the choice is yours, to see it in any of them. Like the
game, a shield shows the part of the coat of arms the government asks for, so
the edges of a narrow shield, and the top of a title's, are cut away. The
previews of the other two games are offered only for their own flags, and the
other way round.

Crusader Kings 3 also orders placements by **Depth**: they are drawn from the
deepest to the shallowest, whichever layer they belong to, so a placement can
sit behind a layer listed below it. The editor draws them that way, keeps the
depth when it saves, and offers the field for every placement of a Crusader
Kings 3 coat of arms.

### Saving and exporting

| Menu entry                                   | Effect |
|----------------------------------------------|--------|
| **File → Save** (`Ctrl+S`)                   | Writes the flag back into the file it came from. Only its own definition changes; the rest of the file stays as it is. |
| **File → Save To File...** (`Ctrl+Shift+S`)  | Puts the flag into a file of your choosing, replacing a flag of the same name in it or adding it at the end. |
| **File → Copy Script**                       | Copies the flag's script to the clipboard. |
| **File → Export Image...**                   | Saves the flag as a 768 × 512 PNG image, or 512 × 512 for Crusader Kings 3. |

Values a file wrote with `@variables` or `@[expressions]` are saved as the
numbers they came to.

Renaming a flag and saving it asks what the new name means: **Rename** gives
the definition it was read from the new name, and **Add as New Flag** leaves
that one as it is and writes the flag beside it. That is the way to build a
variant of a coat of arms, for one form of government or one ideology, from
the flag it starts out as.

The tool asks before it throws away unsaved changes.

### Settings

**Settings → Interface Scale** makes the whole interface larger for high
resolution displays. **View → Reset Layout** puts the panels back where they
started.

Settings are stored in `%AppData%\pdx-flag-builder` on Windows, in
`~/.config/pdx-flag-builder` on Linux and in
`~/Library/Application Support/pdx-flag-builder` on a Mac.

## Building

The tool is written in Go and draws with [raylib](https://www.raylib.com/) and
[Dear ImGui](https://github.com/ocornut/imgui). Both are C and C++ libraries that
are compiled along with it, so a C and C++ compiler is needed as well as Go.

The game's files are read by
[pdx-parser-go](https://github.com/kaiser-chris/pdx-parser-go), which knows the
script language of the Paradox games, how a game and its mods are combined, and
how a coat of arms is written. The pictures and the cloth the flag is waved on
are read by [pdx-asset-go](https://github.com/kaiser-chris/pdx-asset-go), which
reads the games' mesh files and their textures, DDS through
[dds-go](https://github.com/kaiser-chris/dds-go). To build against checkouts of
them next to this one, rather than the released versions, put a `go.work`
beside this file:

```
go work init . ../pdx-parser-go ../pdx-asset-go ../dds-go
```

The first build compiles raylib and Dear ImGui and takes a few minutes. Later
builds use Go's build cache and take seconds.

### Windows

1. Install [Go](https://go.dev/dl/), in the version `go.mod` asks for or newer.
2. Install a MinGW-w64 toolchain, for example
   [w64devkit](https://github.com/skeeto/w64devkit) or the one that comes with
   [MSYS2](https://www.msys2.org/), and put its `bin` folder on `PATH` so that
   `gcc` can be found.
3. Build:

   ```bat
   build.bat
   ```

   The executable lands in `bin\windows`.

### Linux

1. Install [Go](https://go.dev/dl/), in the version `go.mod` asks for or newer.
2. Install a compiler and the OpenGL, X11 and Wayland development files. On
   Debian and Ubuntu:

   ```bash
   sudo apt-get install build-essential libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
   ```

3. Build:

   ```bash
   ./build.sh
   ```

   The executable lands in `bin/linux`.

### macOS

1. Install [Go](https://go.dev/dl/), in the version `go.mod` asks for or newer.
2. Install the Xcode command line tools with `xcode-select --install`.
3. Build:

   ```bash
   ./build.sh
   ```

   The application lands in `bin/macos`, built for both Apple silicon and Intel,
   with a zip of it beside it.

### Makefile

With `make` installed, the `Makefile` covers the everyday tasks:

| Command        | Effect |
|----------------|--------|
| `make build`   | Builds a development executable into `bin/` |
| `make run`     | Builds it and starts it |
| `make release` | Builds an optimised executable, without a console window on Windows |
| `make app`     | Builds the application for macOS, which needs a Mac |
| `make msix`    | Packs a Microsoft Store package on Windows, see below |
| `make test`    | Runs the tests |
| `make uitest`  | Runs the interface tests as well, which open a hidden window and so need a display |
| `make vet`     | Checks the code with `go vet` |

### Microsoft Store package

`packaging/msix/build-msix.ps1` builds the Windows executable and packs it into an
MSIX package for the Microsoft Store, in `bin/msix`. It needs the Windows SDK,
whose `makeappx` and `makepri` do the packing, besides Go and MinGW:

```bat
powershell -ExecutionPolicy Bypass -File packaging\msix\build-msix.ps1
```

The package takes its version from the code, so running it on a release commit
packs that release. It is not signed; the Store signs what it publishes.

### Tests

The tests that read a real installation run when `PDX_GAME_DIR` points at a game
or mod folder:

```bash
PDX_GAME_DIR="/path/to/Victoria 3/game" go test ./...
```
