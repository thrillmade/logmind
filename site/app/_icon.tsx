import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { ImageResponse } from "next/og";

// The wordmark's first letter and its red full stop, at any size.
export async function drawIcon(size: number) {
  const data = await readFile(
    join(process.cwd(), "app/_fonts/fraunces-icon.ttf"),
  );
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          background: "#0e0c0a",
          color: "#f1ece3",
          fontSize: size * 0.88,
          lineHeight: 1,
        }}
      >
        <span>l</span>
        <span style={{ color: "#c44536" }}>.</span>
      </div>
    ),
    { width: size, height: size, fonts: [{ name: "Fraunces", data }] },
  );
}
