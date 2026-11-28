# Engacho! Madori

An application for creating custom levels in _Engacho! for WonderSwan_.

<img width="889" height="641" alt="スクリーンショット 2026-11-24 22 47 00" src="https://github.com/user-attachments/assets/a690892a-25f8-4141-9e58-63bf60ef0195" />

## Getting started

1. Open up a legally obtained copy of _Engacho! for WonderSwan_ using either `open` from the `file` dropdown menu, or Cmd+O/Ctrl+O
2. Navigate to your preferred level and begin editing
3. Once satisfied, click `Save to rom`
4. Open the saved rom in the emulator of your choice

## Navigation toolbar

- **Save to rom** - Save the current level to the rom (this is not reversibe, so make a copy). Levels that have been modified and not saved to rom will persist until closing the app

- **Room** - The currently selected room. Rooms are collections of levels and correspond to the game menu as follows:
  - **14-18** - Training
  - **00-04** - Puzzle
  - **05-09** - Vs Com
  - **19** - Battle (multiplayer only)
  - **0A-0E** - ??????? (Extra 100 puzzles after clearing "Puzzle")
  - **0F-1A** - Unused and demo levels (not accessible through conventional gameplay)

  Outside of Training and Battle, rooms consist of 20 levels with the last one usually being a Vs Com style showdown

- **Level** - The selected level from the current room
- **Versus** - Indicates whether a level is a _Vs Com_ style level (currently not editable)
- **Step Count** - The number of steps you have to clear the level (limited to even numbers)
- **Tile Set** - The currently selected tileset
- **Revert** - Undo all changes and revert the current level to what's on the rom

## Canvas

Levels take place on a 7x7 grid, but the full screen is a 7x9 grid with the top and bottom rows unused for walkable tiles

## Character List

Normal levels can contain a maximum of eight NPCs, whereas _Vs Com_ style levels can contain up to nine. However, in a _Vs Com_ style level the second character in the list is the "rival", i.e. the character you need to defeat in order to clear the stage

The first character in the list is always the player character

Characters in the list can be swapped around via drag and drop

## Palette

Contains the tiles and characters available to be used on the canvas. Tiles can be painted quickly by dragging the cursor across the canvas while holding down left click. Characters must all be placed individually by clicking

The eraser is capable of erasing both tiles and characters and can be dragged across the canvas while holding down left click similar to tiles

## Future additions/imporvements

- Improved code structure
- Ability to save levels to rom w/o overwriting the original rom file
- Ability to unlock all levels from the start
- Switching between regular and _Vs Com_ style levels (may or may not be possible, needs more research)
- Potential Playstation version support (needs more research)

## Building/running from source

Information on running wails apps can be found in the wails' [documentation](https://wails.io/)

## Notes

I do not have access to a flashcart, so nothing has been confirmed on real hardware

## AI usage

While I can not speak for the libraries leveraged by this project, I can say that no gen AI has been used in the creation of my code
