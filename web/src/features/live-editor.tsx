"use client";
import { clientId } from "@/lib/client-id";
import { LanguageSelect } from "@/features/language-select";
import { runtimes, supported, type Language } from "@/domain/languages";
import { useEffect, useRef, useState } from "react";
import {
  useRoomContext,
  useConnectionState,
  useParticipants,
} from "@livekit/components-react";
import {
  ConnectionState,
  RoomEvent,
  type RemoteParticipant,
} from "livekit-client";
import * as Y from "yjs";
import { basicSetup } from "codemirror";
import { EditorView, keymap, placeholder } from "@codemirror/view";
import { go } from "@codemirror/lang-go";
import { python } from "@codemirror/lang-python";
import { javascript } from "@codemirror/lang-javascript";
import { oneDark } from "@codemirror/theme-one-dark";
import { yCollab, yUndoManagerKeymap } from "y-codemirror.next";
import { indentWithTab } from "@codemirror/commands";

const chunk = 12000;
const maxBytes = 1024 * 1024;
const remote = Symbol("remote");

export function LiveEditor({
  task,
  label,
  allowed,
  onChange,
}: {
  task: string;
  label: string;
  allowed: string[];
  onChange?: (code: string, language: Language) => void;
}) {
  const room = useRoomContext();
  const connected = useConnectionState() === ConnectionState.Connected;
  const participants = useParticipants();
  const [doc] = useState(() => new Y.Doc());
  const [warning, setWarning] = useState("");
  const editor = useRef<HTMLDivElement>(null);
  const meta = doc.getMap<string>("settings");
  const options = supported(allowed);
  const [language, setLanguage] = useState(options[0]);
  const text = doc.getText(language);
  useEffect(() => {
    function sync() {
      const l =
        supported(allowed).find((k) => k === meta.get("language")) ??
        supported(allowed)[0];
      setLanguage(l);
      onChange?.(doc.getText(l).toString(), l);
    }
    meta.observe(sync);
    return () => meta.unobserve(sync);
  }, [meta, doc, allowed, onChange]);
  useEffect(() => {
    const display = () => onChange?.(text.toString(), language);
    text.observe(display);
    return () => text.unobserve(display);
  }, [text, onChange, language]);
  useEffect(() => {
    if (!editor.current) return;
    const manager = new Y.UndoManager(text);
    const view = new EditorView({
      parent: editor.current,
      doc: text.toString(),
      extensions: [
        keymap.of([...yUndoManagerKeymap, indentWithTab]),
        basicSetup,
        oneDark,
        { go, python, javascript }[language](),
        placeholder(runtimes[language].sample),
        EditorView.contentAttributes.of({
          "aria-label": "Код на " + runtimes[language].label + " · " + label,
        }),
        EditorView.editable.of(connected),
        EditorView.theme({
          "&": { height: "100%", fontSize: "14px" },
          ".cm-scroller": {
            fontFamily: "ui-monospace,Menlo,monospace",
            lineHeight: "1.65",
            overflow: "auto",
          },
          ".cm-content": { padding: "16px 0" },
          ".cm-line": { paddingLeft: "12px" },
        }),
        yCollab(text, null, { undoManager: manager }),
      ],
    });
    return () => {
      view.destroy();
      manager.destroy();
    };
  }, [text, language, label, connected]);
  useEffect(() => {
    if (!connected) return;
    const prefix = "go/" + task + "/";
    const pending = new Map<string, { data: Uint8Array; offset: number }>();
    let queue = Promise.resolve();
    function send(kind: string, bytes: Uint8Array, to?: string) {
      if (bytes.length > maxBytes) {
        setWarning("Слишком большой объём изменений для синхронизации");
        return;
      }
      queue = queue
        .then(async () => {
          const id = clientId();
          for (let offset = 0; offset < bytes.length; offset += chunk) {
            await room.localParticipant.publishData(
              bytes.slice(offset, offset + chunk),
              {
                reliable: true,
                topic: prefix + [kind, id, bytes.length, offset].join("/"),
                destinationIdentities: to ? [to] : undefined,
              },
            );
          }
        })
        .catch(() =>
          setWarning(
            "Связь прервалась. Проверьте синхронизацию с собеседником.",
          ),
        );
    }
    function sync() {
      send("hello", Y.encodeStateVector(doc));
    }
    function receive(
      bytes: Uint8Array,
      peer?: RemoteParticipant,
      _kind?: unknown,
      topic?: string,
    ) {
      if (!peer || !topic?.startsWith(prefix)) return;
      const [kind, id, total, start] = topic.slice(prefix.length).split("/");
      const size = Number(total),
        offset = Number(start);
      if (
        !["hello", "update"].includes(kind) ||
        !Number.isInteger(size) ||
        size <= 0 ||
        size > maxBytes ||
        !bytes.length ||
        bytes.length > chunk
      )
        return;
      // Ordered reliable packets allow one bounded buffer per sender.
      if (offset === 0)
        pending.set(peer.identity, { data: new Uint8Array(size), offset: 0 });
      const part = pending.get(peer.identity);
      if (
        !id ||
        !part ||
        part.offset !== offset ||
        part.data.length !== size ||
        offset + bytes.length > size
      )
        return;
      part.data.set(bytes, offset);
      part.offset += bytes.length;
      if (part.offset !== size) return;
      pending.delete(peer.identity);
      try {
        if (kind === "hello")
          send("update", Y.encodeStateAsUpdate(doc, part.data), peer.identity);
        else Y.applyUpdate(doc, part.data, remote);
      } catch {
        setWarning("Не удалось получить изменения кода.");
      }
    }
    function publish(bytes: Uint8Array, origin: unknown) {
      if (origin !== remote) send("update", bytes);
    }
    room.on(RoomEvent.DataReceived, receive);
    room.on(RoomEvent.ParticipantConnected, sync);
    doc.on("update", publish);
    sync();
    const timer = setInterval(sync, 15000);
    return () => {
      clearInterval(timer);
      doc.off("update", publish);
      room.off(RoomEvent.DataReceived, receive);
      room.off(RoomEvent.ParticipantConnected, sync);
    };
  }, [room, doc, task, connected]);
  return (
    <div className="space-y-2">
      <p className="text-sm text-muted-foreground" role="status">
        {connected
          ? "В комнате · " + participants.length
          : "Подключаем редактор…"}
      </p>
      <LanguageSelect
        options={options}
        value={language}
        onChange={(l) => meta.set("language", l)}
      />
      <div className="overflow-hidden rounded-xl border border-white/10 bg-[#21252b] text-slate-200">
        <div className="flex items-center justify-between border-b border-white/10 px-4 py-2 font-mono text-xs">
          <span>
            main.{{ go: "go", python: "py", javascript: "js" }[language]}
          </span>
          <span className="text-slate-400">UTF-8 · Tab ⇥</span>
        </div>
        <div ref={editor} className="h-[clamp(240px,45dvh,1000px)]" />
      </div>
      {warning && <p role="alert">{warning}</p>}
    </div>
  );
}
