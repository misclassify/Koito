import { useState } from "react";
import SubHeader from "../primitives/SubHeader";

const SIZE = 20;

// Splits a file into small request bodies, staying under Vercel's size limit.
function toBatches(name: string, text: string) {
  let kind: string;
  let items: any[];
  let wrap: (part: any[]) => string;
  if (name.endsWith(".jsonl")) {
    kind = "listenbrainz";
    items = text.split("\n").filter((line) => line.trim());
    wrap = (part) => part.join("\n") + "\n";
  } else {
    const data = JSON.parse(text);
    if (data.scrobbles) {
      kind = "maloja";
      items = data.scrobbles;
      wrap = (part) => JSON.stringify({ scrobbles: part });
    } else if (data.listens) {
      kind = "koito";
      items = data.listens;
      wrap = (part) => JSON.stringify({ ...data, listens: part });
    } else if (Array.isArray(data) && data[0]?.track) {
      kind = "lastfm";
      items = data.flatMap((page) => page.track);
      wrap = (part) => JSON.stringify([{ track: part }]);
    } else if (Array.isArray(data) && data[0]?.ts) {
      kind = "spotify";
      items = data;
      wrap = (part) => JSON.stringify(part);
    } else {
      throw new Error("Unrecognised file");
    }
  }
  const bodies: string[] = [];
  for (let i = 0; i < items.length; i += SIZE) {
    bodies.push(wrap(items.slice(i, i + SIZE)));
  }
  return { kind, bodies };
}

export default function ImportModal() {
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState("");

  const handleFiles = async (files: FileList) => {
    setBusy(true);
    try {
      for (const file of Array.from(files)) {
        const { kind, bodies } = toBatches(file.name, await file.text());
        for (let i = 0; i < bodies.length; i++) {
          setStatus(`${file.name}: batch ${i + 1} of ${bodies.length}`);
          const send = () =>
            fetch(`/apis/web/v1/import?kind=${kind}`, {
              method: "POST",
              body: bodies[i],
            });
          let res = await send();
          if (!res.ok) res = await send();
          if (!res.ok) throw new Error(`${file.name} stopped at batch ${i + 1} (${res.status})`);
        }
      }
      setStatus("Import finished");
    } catch (err) {
      setStatus(String(err));
    }
    setBusy(false);
  };

  return (
    <div>
      <SubHeader>Import</SubHeader>
      <p className="mb-4">
        Spotify, Last.fm, Maloja or Koito .json files, or ListenBrainz .jsonl files. Keep this
        window open until the import finishes.
      </p>
      <input
        type="file"
        multiple
        accept=".json,.jsonl"
        disabled={busy}
        onChange={(e) => e.target.files && handleFiles(e.target.files)}
      />
      {status && <p className="mt-4">{status}</p>}
    </div>
  );
}
