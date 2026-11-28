import styles from "./Palette.module.css";
import { Sprite } from "../../bindings/engachoMadori/backend/models";

interface PaletteProps {
  tileOptions: string[];
  currentSelection: PaletteSelection | null;
  sprites: Sprite[];
  onClick: ({ value, type }: PaletteSelection) => void;
}

export interface PaletteSelection {
  value: number;
  type: string;
}

export const Palette = ({
  onClick,
  tileOptions,
  sprites,
  currentSelection,
}: PaletteProps) => {
  const paletteOpts = [
    {
      src: "/eraser.png",
      tileType: 3,
      optionType: "eraser",
    },
    ...sprites.map((s, i) => {
      return {
        src: `data:image/png;base64,${s.Down}`,
        tileType: i,
        optionType: "entity",
      };
    }),
  ];

  return (
    <section className={styles.pane}>
      <div
        className={`${styles.tile} ${currentSelection?.type === "tile" && currentSelection?.value === 0 ? styles.selected : styles.clickable}`}
      >
        <img
          className={styles.image}
          src={`data:image/png;base64,${tileOptions[0]}`}
          onClick={() => onClick({ value: 0, type: "tile" })}
        />
      </div>
      <div
        className={`${styles.tile} ${currentSelection?.type === "tile" && currentSelection?.value === 2 ? styles.selected : styles.clickable}`}
      >
        <img
          className={styles.image}
          src={`data:image/png;base64,${tileOptions[2]}`}
          onClick={() => onClick({ value: 2, type: "tile" })}
        />
      </div>
      <div className={styles.palette}>
        {paletteOpts.map((option, index) => (
          <div
            key={index}
            className={`${styles.option} ${currentSelection?.type === option.optionType && currentSelection?.value === option.tileType ? styles.selected : styles.clickable}`}
          >
            <img
              key={index}
              className={`${styles.entity} `}
              src={option.src}
              onClick={() =>
                onClick({ value: option.tileType, type: option.optionType })
              }
            />
          </div>
        ))}
      </div>
    </section>
  );
};
