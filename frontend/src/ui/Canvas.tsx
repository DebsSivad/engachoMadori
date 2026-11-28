import styles from "./Canvas.module.css";
import {
  level,
  entity,
  TileSet,
  Sprite,
} from "../../bindings/engachoMadori/backend/models";
import { CalculateRangeLayout } from "../../bindings/engachoMadori/backend/levels";
import { useEffect, useState } from "react";

interface CanvasProps {
  paletteValue: number | null;
  paletteType: string | null;
  tileset: TileSet;
  sprites: Sprite[];
  level: level;
  updateLevelEntry: (level: level) => void;
}

export const Canvas = ({
  paletteValue,
  paletteType,
  tileset,
  level,
  sprites,
  updateLevelEntry,
}: CanvasProps) => {
  return (
    <section className={styles.canvas}>
      <Background bg={tileset.Background} />
      <LayoutLayer
        paletteType={paletteType}
        paletteValue={paletteValue}
        level={level}
        tileset={tileset}
        sprites={sprites}
        updateLevelEntry={updateLevelEntry}
      />
    </section>
  );
};

const Background = ({ bg }: { bg: string }) => {
  return (
    <img src={`data:image/png;base64,${bg}`} className={styles.background} />
  );
};

const validTileValues = [0, 1, 2, 4];

const LayoutLayer = ({
  paletteType,
  paletteValue,
  tileset,
  sprites,
  level,
  updateLevelEntry,
}: CanvasProps) => {
  const [mouseState, setMouseState] = useState(false);
  const handleMouseDown = (event: MouseEvent) => {
    setMouseState(event.button === 0);
  };
  const handleMouseUp = () => setMouseState(false);
  useEffect(() => {
    window.addEventListener("mousedown", handleMouseDown);
    window.addEventListener("mouseup", handleMouseUp);

    return () => {
      window.removeEventListener("mousedown", handleMouseDown);
      window.removeEventListener("mouseup", handleMouseUp);
    };
  });

  const onTileClick = (index: number, mouseState: boolean) => {
    if (!mouseState) return;

    if (paletteType === null || paletteValue === null) return;
    // last row is not editable
    if (index >= 49) return;

    const updatedLayout = [...level.Layout];
    const updatedEntities = [...level.Entities];
    switch (paletteType) {
      case "tile":
        updatedLayout[index] = paletteValue;
        if (
          index + 7 < updatedLayout.length &&
          updatedLayout[index + 7] === 3
        ) {
          updatedLayout[index + 7] = 4;
        }
        break;
      case "entity":
        // max entity count is 10
        if (level.Entities.filter((entity) => entity.Id < 7).length >= 10) {
          return;
        }

        // check if entity is already present at index
        const tableIdx = level.Entities.findIndex(
          (entity) => entity.LayoutIdx === index && entity.Id < 7,
        );
        if (tableIdx >= 0) {
          updatedEntities[tableIdx] = {
            LayoutIdx: index,
            Id: paletteValue,
          };
        } else {
          // I am goddamn sure that findlastindex is supported with estarget as ESNext
          // I get no errors from the ide, but dumbass wails can't find it when trying to compile
          // so different approach
          const newEntityIdx = level.Entities.findIndex(
            (entity: entity, idx) =>
              level.Versus
                ? entity.Id === 0xff
                : entity.Id === 0xff && idx != 1,
          );
          updatedEntities[newEntityIdx] = {
            LayoutIdx: index,
            Id: paletteValue,
          };
        }
        break;
      case "eraser":
        // handle entities
        const entityIdx = level.Entities.findIndex(
          (entity) => entity.LayoutIdx === index && entity.Id < 7,
        );
        if (entityIdx > -1) {
          updatedEntities[entityIdx] = { Id: 0xff, LayoutIdx: 0 };
          // remove entity and skip tile until next pass
          break;
        }

        // handle tiles
        // tile four itself is not deletable due to being a visual flourish
        if (level.Layout[index] === 4) break;

        updatedLayout[index] = paletteValue;

        if (
          index + 7 < updatedLayout.length &&
          updatedLayout[index + 7] === 4
        ) {
          updatedLayout[index + 7] = 3;
        }

        if (index - 7 >= 0 && updatedLayout[index - 7] < 3) {
          updatedLayout[index] = 4;
        }

        break;
    }

    CalculateRangeLayout(
      updatedLayout,
      updatedEntities[0].LayoutIdx,
      updatedEntities[0].Id <= 7,
    ).then((layout) => {
      updateLevelEntry({
        ...level,
        Layout: layout,
        Entities: updatedEntities,
        Modified: true,
      });
    });
  };

  const entityMap = new Map<number, number>(
    level.Entities.filter((entity) => entity.Id < 7).map((entity) => [
      entity.LayoutIdx,
      entity.Id,
    ]),
  );

  return (
    <div className={styles.layoutLayer}>
      {level.Layout.length > 0 &&
        level.Layout.map((tileValue, index) => (
          <div
            key={index}
            className={styles.tile}
            onMouseDown={() => onTileClick(index, true)}
            onMouseEnter={
              paletteType !== "entity"
                ? () => onTileClick(index, mouseState)
                : undefined
            }
          >
            {validTileValues.includes(tileValue) && (
              <img
                src={`data:image/png;base64,${tileset.Tiles[tileValue]}`}
                draggable="false"
                className={styles.tileBackground}
              />
            )}
            {entityMap.get(index) !== undefined && (
              <img
                src={`data:image/png;base64,${tileValue === 1 ? sprites[entityMap.get(index) ?? 0].Sleep : sprites[entityMap.get(index) ?? 0].RelativeToPc}`}
                draggable="false"
                className={styles.sprite}
              />
            )}
          </div>
        ))}
    </div>
  );
};
