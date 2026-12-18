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
import { Textarea } from "@/components/ui/textarea";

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
  onChange: (code: string, language: Language) => void;
}) {
  const room = useRoomContext();
  const connected = useConnectionState() === ConnectionState.Connected;
  const participants = useParticipants();
  const [doc] = useState(() => new Y.Doc());
  const [warning, setWarning] = useState("");
  const editor = useRef<HTMLTextAreaElement>(null);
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
      onChange(doc.getText(l).toString(), l);
    }
    meta.observe(sync);
    return () => meta.unobserve(sync);
  }, [meta, doc, allowed, onChange]);
  useEffect(() => {
    const input = editor.current!;
    function display(event: Y.YTextEvent) {
      const code = text.toString();
      if (event.transaction.origin === remote) {
        let cursor = input.selectionStart;
        let index = 0;
        for (const op of event.delta) {
          if (op.retain) index += op.retain;
          if (typeof op.insert === "string") {
            if (index <= cursor) cursor += op.insert.length;
            index += op.insert.length;
          }
          if (op.delete && index < cursor)
            cursor -= Math.min(op.delete, cursor - index);
        }
        input.value = code;
        input.setSelectionRange(cursor, cursor);
      }
      if (
        (supported(allowed).find((k) => k === meta.get("language")) ??
          supported(allowed)[0]) === language
      )
        onChange(code, language);
    }
    text.observe(display);
    return () => text.unobserve(display);
  }, [text, onChange, language, meta, allowed]);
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
      <Textarea
        key={language}
        defaultValue={text.toString()}
        ref={editor}
        aria-label={"Код на " + runtimes[language].label + " · " + label}
        disabled={!connected}
        spellCheck={false}
        maxLength={262144}
        className="min-h-72 font-mono"
        placeholder={runtimes[language].sample}
        onChange={(event) => {
          const before = text.toString(),
            after = event.target.value;
          let left = 0,
            right = 0;
          while (left < before.length && before[left] === after[left]) left++;
          while (
            right < Math.min(before.length, after.length) - left &&
            before[before.length - 1 - right] ===
              after[after.length - 1 - right]
          )
            right++;
          doc.transact(() => {
            const removed = before.length - left - right;
            if (removed) text.delete(left, removed);
            const added = after.slice(left, after.length - right);
            if (added) text.insert(left, added);
          });
        }}
      />
      {warning && <p role="alert">{warning}</p>}
    </div>
  );
}
