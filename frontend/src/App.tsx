import { useState } from "react";
import { CalculateRangeLayout } from "../bindings/engachoMadori/backend/levels";
import styles from "./App.module.css";
import { Palette, PaletteSelection } from "./ui/Palette";
import { Canvas } from "./ui/Canvas";
import { EntityTable } from "./ui/EntityTable";
import { Navigation } from "./ui/Navigation";
import { Events } from "@wailsio/runtime";
import { GetTileSet } from "../bindings/engachoMadori/backend/gfx";
import {
  level,
  entity,
  TileSet,
  Sprite,
} from "../bindings/engachoMadori/backend/models";

function App() {
  const [level, setLevel] = useState<level>();
  const [tileset, setTileset] = useState<TileSet>();
  const [sprites, setSprites] = useState<Sprite[]>();
  const [paletteSelection, setPaletteSelection] =
    useState<PaletteSelection | null>(null);

  Events.Once("sprites_processed", (event) => {
    setSprites(event.data);
  });

  Events.Once("default_level", (event) => {
    const { data } = event;
    setLevel(data);

    GetTileSet(data.TileSet).then(setTileset);
  });

  const updateEntities = (entities: entity[]) => {
    if (!level) return;
    const updatedLevel = {
      ...level,
      Modified: true,
      Entities: entities,
    };

    // maybe just have it check to see if the index has changed
    if (entities[0] === level.Entities[0]) {
      updateLevel(updatedLevel);
      // recalculate range if PC entry has changed
    } else {
      CalculateRangeLayout(
        level.Layout,
        entities[0].LayoutIdx,
        entities[0].Id < 7,
      ).then((layout) => {
        updatedLevel.Layout = layout;
        updateLevel(updatedLevel);
      });
    }
  };

  const updateLevel = (newLevel: level) => {
    setLevel(newLevel);
  };

  return (
    <div className={styles.app}>
      <Navigation
        lvl={level}
        updateLevel={updateLevel}
        updateTileSet={setTileset}
      />
      <div className={styles.window}>
        <div className={styles.test}>
          {level && tileset && sprites && (
            <>
              <Canvas
                paletteType={paletteSelection ? paletteSelection.type : null}
                paletteValue={paletteSelection ? paletteSelection.value : null}
                level={level}
                tileset={tileset}
                sprites={sprites}
                updateLevelEntry={updateLevel}
              />
              <EntityTable
                versus={level.Versus}
                entities={level.Entities}
                sprites={sprites}
                updateTable={updateEntities}
              />
            </>
          )}
        </div>
        {level && tileset && sprites && (
          <Palette
            tileOptions={tileset.Tiles}
            sprites={sprites}
            onClick={setPaletteSelection}
            currentSelection={paletteSelection}
          />
        )}
      </div>
    </div>
  );
}

export default App;
