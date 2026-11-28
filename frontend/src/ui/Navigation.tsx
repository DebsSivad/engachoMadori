import styles from "./Navigation.module.css";
import { useState } from "react";
import { Events } from "@wailsio/runtime";
import {
  GetLevelKeysByRoomKey,
  GetLevelByKeys,
  Revert,
  RecordModifications,
  SaveToRom,
} from "../../bindings/engachoMadori/backend/levels";
import { GetTileSet } from "../../bindings/engachoMadori/backend/gfx";
import { level, TileSet } from "../../bindings/engachoMadori/backend/models";

interface NavigationProps {
  lvl: level | undefined;
  updateLevel: (level: level) => void;
  updateTileSet: (ts: TileSet) => void;
}
const tileSetOptions = ["00", "01", "02", "03", "04", "05", "06", "07"];

export const Navigation = ({
  lvl,
  updateLevel,
  updateTileSet,
}: NavigationProps) => {
  const [levelOptions, setLevelOptions] = useState<string[]>([]);
  const [levelSelectorOpen, setLevelSelectorOpen] = useState(false);
  const [selectedLevel, setSelectedLevel] = useState("");

  const [roomOptions, setRoomOptions] = useState<string[]>([]);
  const [roomSelectorOpen, setRoomSelectorOpen] = useState(false);
  const [selectedRoom, setSelectedRoom] = useState("");

  const [tileSetSelectorOpen, setTileSetSelectorOpen] = useState(false);

  Events.Once("room_options", (event) => {
    const { data } = event;

    setRoomOptions(data);
    setSelectedRoom(data[0]);

    GetLevelKeysByRoomKey(data[0]).then((keys) => {
      setLevelOptions(keys);
      setSelectedLevel(keys[0]);
    });
  });

  // for some reason going to 1a causes bad thing
  const onRoomSelect = async (roomKey: string) => {
    if (roomKey === selectedRoom) return;
    setRoomSelectorOpen(false);
    setSelectedRoom(roomKey);

    GetLevelKeysByRoomKey(roomKey)
      .then((keys) => {
        setLevelOptions(keys);
        setSelectedLevel(keys[0]);
        return GetLevelByKeys(roomKey, keys[0]);
      })
      .then((lvl) => {
        updateLevel(lvl);
        return GetTileSet(lvl.TileSet);
      })
      .then(updateTileSet);

    if (lvl.Modified) {
      RecordModifications(lvl, selectedRoom, selectedLevel).then();
    }
  };

  const onLevelSelect = (levelKey: string) => {
    if (levelKey === selectedLevel) return;
    setLevelSelectorOpen(false);
    setSelectedLevel(levelKey);

    GetLevelByKeys(selectedRoom, levelKey)
      .then((lvl) => {
        updateLevel(lvl);
        return GetTileSet(lvl.TileSet);
      })
      .then(updateTileSet);

    if (lvl.Modified) {
      RecordModifications(lvl, selectedRoom, selectedLevel).then();
    }
  };

  const onTileSetSelect = (tileSet: string) => {
    const tileSetInt = parseInt(tileSet);
    if (Number.isNaN(tileSet)) return;

    setTileSetSelectorOpen(false);
    GetTileSet(tileSetInt).then(updateTileSet);
    updateLevel({ ...lvl, TileSet: tileSetInt, Modified: true });
  };

  const onStepCountChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    let steps = parseInt(e.target.value);
    if (Number.isNaN(steps)) return;
    // game internally doubles the stepcount byte, meaning only even values are possible
    if (steps % 2 !== 0) {
      steps++;
    }

    if (steps > 512) {
      steps = 512;
    }

    if (steps < 0) {
      steps = 0;
    }
    updateLevel({ ...lvl, StepCount: steps, Modified: true });
  };

  const saveToRom = () => {
    if (lvl.Modified) {
      SaveToRom(lvl, selectedRoom, selectedLevel)
        .then(() => GetLevelByKeys(selectedRoom, selectedLevel))
        .then(updateLevel);
    }
  };

  return (
    <div className={styles.levelNav}>
      <button onClick={saveToRom} disabled={!lvl?.Modified}>
        Save to rom
      </button>
      Room
      <div
        className={`${styles.selector} ${styles.hexOptions}`}
        onClick={() => {
          setRoomSelectorOpen(!roomSelectorOpen);
          setLevelSelectorOpen(false);
          setTileSetSelectorOpen(false);
        }}
      >
        {selectedRoom.toUpperCase()}
        {roomSelectorOpen && (
          <div className={styles.selectorDropdown}>
            {roomOptions.map((option) => (
              <div
                className={styles.selectorOption}
                key={option}
                onClick={() => onRoomSelect(option)}
              >
                {option.toUpperCase()}
              </div>
            ))}
          </div>
        )}
      </div>
      Level
      <div
        className={`${styles.selector} ${styles.addrOptions}`}
        onClick={() => {
          setLevelSelectorOpen(!levelSelectorOpen);
          setRoomSelectorOpen(false);
          setTileSetSelectorOpen(false);
        }}
      >
        {selectedLevel.toUpperCase()}
        {levelSelectorOpen && (
          <div className={styles.selectorDropdown}>
            {levelOptions.map((option) => (
              <div
                className={styles.selectorOption}
                key={option}
                onClick={() => onLevelSelect(option)}
              >
                {option.toUpperCase()}
              </div>
            ))}
          </div>
        )}
      </div>
      Versus
      <input type="checkbox" checked={lvl?.Versus} readOnly={true}></input>
      <label>
        Step Count{" "}
        <input
          type="number"
          max={512}
          min={0}
          step={2}
          pattern="(?:0|[1-9]\d*)"
          onKeyDown={(e) => e.preventDefault()}
          value={lvl?.StepCount > 0 ? lvl?.StepCount.toString() : ""}
          onChange={onStepCountChange}
        />
      </label>
      Tile Set
      <div
        className={`${styles.selector} ${styles.hexOptions}`}
        onClick={() => {
          setTileSetSelectorOpen(!tileSetSelectorOpen);
          setLevelSelectorOpen(false);
          setRoomSelectorOpen(false);
        }}
      >
        {lvl?.TileSet.toString().padStart(2, "0") ?? ""}
        <div className={styles.selectorDropdown}>
          {tileSetSelectorOpen &&
            tileSetOptions.map((option) => (
              <div
                className={styles.selectorOption}
                key={option}
                onClick={() => onTileSetSelect(option)}
              >
                {option}
              </div>
            ))}
        </div>
      </div>
      <button
        disabled={!lvl?.Modified}
        onClick={() => {
          Revert(selectedRoom, selectedLevel)
            .then((romLevel) => {
              if (!romLevel) {
                return GetTileSet(lvl);
              }
              updateLevel(romLevel);
              return GetTileSet(romLevel?.TileSet ?? 0);
            })
            .then(updateTileSet);
        }}
      >
        Revert
      </button>
    </div>
  );
};
