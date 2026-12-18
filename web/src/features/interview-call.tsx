"use client";
import {
  LiveKitRoom,
  RoomAudioRenderer,
  VideoTrack,
  useTracks,
  TrackToggle,
  useConnectionState,
  StartAudio,
} from "@livekit/components-react";
import { Track, ConnectionState } from "livekit-client";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

function Participants({ expanded }: { expanded: boolean }) {
  const tracks = useTracks([Track.Source.Camera, Track.Source.ScreenShare]);
  const connected = useConnectionState() === ConnectionState.Connected;
  return (
    <>
      <div className="text-xs text-white" role="status">
        {connected ? "Видеосвязь подключена" : "Подключение к видеосерверу…"}
      </div>
      <div
        className={cn(
          "grid gap-2 overflow-auto grid-cols-2",
          expanded ? "flex-1 items-center" : "max-h-64",
        )}
      >
        {tracks.map((t) => (
          <div
            key={t.publication.trackSid}
            className={cn(
              "relative rounded-lg bg-black overflow-hidden",
              t.source === Track.Source.ScreenShare && "col-span-2",
            )}
          >
            <VideoTrack
              trackRef={t}
              className="w-full aspect-video object-contain"
            />
            <span className="absolute bottom-1 left-1 rounded bg-black/70 text-white text-xs px-2 py-1">
              {t.participant.name}
            </span>
          </div>
        ))}
      </div>
      <RoomAudioRenderer />
      <StartAudio label="Включить звук" className="text-white text-sm" />
    </>
  );
}

export default function InterviewCall({
  url,
  token,
  leave,
  expanded,
  toggle,
  children,
  mediaOnJoin = true,
}: {
  url: string;
  token: string;
  leave: () => void;
  expanded: boolean;
  toggle: () => void;
  children?: React.ReactNode;
  mediaOnJoin?: boolean;
}) {
  const { notify } = useAppUi();
  return (
    <LiveKitRoom
      serverUrl={url}
      token={token}
      audio={mediaOnJoin}
      video={mediaOnJoin}
      onDisconnected={leave}
      onError={() =>
        notify(
          "Ошибка видеосвязи. Проверьте сеть и доступ к устройствам",
          "error",
        )
      }
      className="bg-slate-950 p-3 flex flex-1 flex-col gap-3"
    >
      <Participants expanded={expanded} />
      <div className="flex flex-wrap gap-2 items-center justify-center">
        {(
          [
            [Track.Source.Microphone, "Микрофон"],
            [Track.Source.Camera, "Камера"],
            [Track.Source.ScreenShare, "Экран"],
          ] as const
        ).map(([source, label]) => (
          <Button key={source} asChild size="sm" variant="outline">
            <TrackToggle
              source={source}
              showIcon={false}
              className="data-[lk-enabled=true]:bg-brand-100 data-[lk-enabled=true]:text-brand-800"
            >
              {label}
            </TrackToggle>
          </Button>
        ))}
        <Button size="sm" variant="outline" onClick={toggle}>
          {expanded ? "Свернуть" : "Развернуть"}
        </Button>
        <Button size="sm" variant="destructive" onClick={leave}>
          Выйти из звонка
        </Button>
      </div>
      {children}
    </LiveKitRoom>
  );
}
