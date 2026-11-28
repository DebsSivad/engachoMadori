import { useState } from "react";
import styles from "./EntityTable.module.css";
import { entity, Sprite } from "../../bindings/engachoMadori/backend/models";

interface EntityTableProps {
  versus: boolean;
  entities: entity[];
  sprites: Sprite[];
  updateTable: (table: entity[]) => void;
}

export const EntityTable = ({
  versus,
  entities,
  sprites,
  updateTable,
}: EntityTableProps) => {
  const [dragIdx, setDragIdx] = useState<number | null>(null);

  const handleDragStart = (idx: number) => {
    if (idx === 1 && !versus) return;
    setDragIdx(idx);
  };

  const handleDragOver = (e: React.DragEvent<HTMLDivElement>) => {
    e.stopPropagation();
    e.preventDefault();
  };

  const handleDrop = (idx: number) => {
    if (dragIdx === null) return;
    // slot two is unused in non-versus levels
    if (idx === 1 && !versus) return;

    const newTable = [...entities];
    const draggedItem = newTable.splice(dragIdx, 1)[0];
    newTable.splice(idx, 0, draggedItem);
    if (!versus && newTable[1].Id != 0xff) {
      const newIdx = newTable.findIndex((entity) => entity.Id === 0xff);
      newTable[newIdx] = newTable[1];
      newTable[1] = { Id: 0xff, LayoutIdx: 0 };
    }
    updateTable(newTable);
    setDragIdx(null);
  };

  return (
    <>
      {/* https://www.youtube.com/watch?v=zBHvLTndjNE 
        for some reason draging and dropping something is causing
        mouse state to stay as clicked
      */}
      <div className={styles.table}>
        {entities.map((entity, idx) => (
          <div
            key={idx}
            className={`${styles.entry} ${idx === 1 && !versus ? styles.disabled : ""} ${entity.Id < 7 ? styles.draggable : ""}`}
            onDragStart={() => handleDragStart(idx)}
            onDragOver={handleDragOver}
            onDrop={() => handleDrop(idx)}
          >
            <div>{idx === 0 ? "PC" : idx > 1 ? "NPC" : "Rival"}</div>
            {entity.Id < 7 && (
              <img
                className={styles.entryIcon}
                src={`data:image/png;base64,${sprites[entity.Id].Down}`}
              />
            )}
          </div>
        ))}
      </div>
    </>
  );
};
