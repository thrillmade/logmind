import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { ImageResponse } from "next/og";

export const size = { width: 1200, height: 630 };
export const contentType = "image/png";
export const alt =
  "Write down why. logmind is a small command-line tool that keeps the reasons behind a project’s changes.";

const font = (file: string) =>
  readFile(join(process.cwd(), "app/_fonts", file));

export default async function OpenGraphImage() {
  const stop = <span style={{ color: "#c44536" }}>.</span>;
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          padding: "64px 72px",
          background: "#0e0c0a",
          color: "#f1ece3",
          fontFamily: "Fraunces",
        }}
      >
        <div style={{ display: "flex", fontSize: 48, letterSpacing: "-0.02em" }}>
          logmind{stop}
        </div>
        <div
          style={{
            display: "flex",
            fontSize: 188,
            lineHeight: 1,
            letterSpacing: "-0.04em",
            whiteSpace: "pre",
          }}
        >
          Write down <span style={{ fontStyle: "italic" }}>why</span>
          {stop}
        </div>
        <div
          style={{
            display: "flex",
            fontSize: 44,
            lineHeight: 1.3,
            textWrap: "balance",
          }}
        >
          A small command-line tool that keeps the reasons behind a project’s
          changes.
        </div>
      </div>
    ),
    {
      ...size,
      fonts: [
        { name: "Fraunces", data: await font("fraunces-light.ttf") },
        {
          name: "Fraunces",
          data: await font("fraunces-light-italic.ttf"),
          style: "italic",
        },
      ],
    },
  );
}
