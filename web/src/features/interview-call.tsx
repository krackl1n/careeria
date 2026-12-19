"use client";
import {
  LiveKitRoom,
  RoomAudioRenderer,
  VideoTrack,
  useTracks,
  TrackToggle,
  useConnectionState,
  StartAudio,
  useParticipants,
  usePreviewTracks,
} from "@livekit/components-react";
import { Track, ConnectionState } from "livekit-client";
import Link from "next/link";
import {
  useCallback,
  useState,
  useEffect,
  useRef,
  useMemo,
  type ReactNode,
} from "react";
import {
  Video,
  VideoOff,
  Mic,
  MicOff,
  MonitorUp,
  PhoneOff,
  CodeXml,
  Users,
  ArrowRight,
  Maximize,
  Minimize,
  ShieldCheck,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useSessionQuery } from "@/components/providers";
import { useMutation } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";

type Devices = { audio: boolean; video: boolean };
type Connection = { url: string; token: string };
const control =
  "inline-flex max-sm:px-3 cursor-pointer items-center justify-center gap-2 rounded-full bg-white/10 px-4 py-3 text-sm font-medium hover:bg-white/20 focus-visible:ring-2 focus-visible:ring-blue-400 [&_svg]:size-5";

function Preview({ video, audio, name }: { name: string } & Devices) {
  const ref = useRef<HTMLVideoElement>(null);
  const [error, setError] = useState(false);
  const options = useMemo(() => ({ video, audio }), [video, audio]);
  const tracks = usePreviewTracks(
    options,
    useCallback(() => setError(true), []),
  );
  const camera = tracks?.find((t) => t.kind === Track.Kind.Video);

  useEffect(() => {
    const node = ref.current;
    if (camera && node && video) {
      camera.attach(node);
      return () => {
        camera.detach(node);
      };
    }
  }, [camera, video]);
  return (
    <div className="relative grid aspect-video min-w-0 place-items-center overflow-hidden rounded-3xl bg-[#222633]">
      {video && camera && !error ? (
        <video
          ref={ref}
          autoPlay
          playsInline
          muted
          className="absolute inset-0 size-full -scale-x-100 object-cover"
        />
      ) : (
        <div className="grid justify-items-center gap-4">
          <div className="grid size-20 place-items-center rounded-full bg-indigo-400 text-3xl font-semibold text-slate-950">
            {name.slice(0, 1)}
          </div>
          <span className="text-sm text-slate-300">
            {error
              ? "Разрешите доступ к устройствам в браузере"
              : video
                ? "Подключаем камеру…"
                : "Камера выключена"}
          </span>
        </div>
      )}
      <span className="absolute top-5 left-5 rounded-xl bg-black/40 px-3 py-1 text-sm">
        {name}
      </span>
    </div>
  );
}

function Stage({
  children,
  leave,
  title,
}: {
  children: ReactNode;
  leave: () => void;
  title: string;
}) {
  const [code, setCode] = useState(false);
  const [full, setFull] = useState(false);
  const connected = useConnectionState() === ConnectionState.Connected;
  const people = useParticipants();
  const tracks = useTracks([Track.Source.Camera, Track.Source.ScreenShare]);
  const share = tracks.find((t) => t.source === Track.Source.ScreenShare);
  return (
    <div className="flex h-dvh flex-col gap-3 p-3 sm:p-5">
      <header className="flex items-center justify-between gap-3">
        <h1 className="truncate font-semibold">{title}</h1>
        <div className="flex shrink-0 items-center gap-3 text-xs">
          <span className="sr-only text-slate-300 sm:not-sr-only" role="status">
            {connected ? "Видеосвязь подключена" : "Подключение…"}
          </span>
          <Users size={16} />
          {people.length}
        </div>
      </header>
      <div
        className={cn(
          "flex min-h-0 flex-1 gap-3",
          code && "flex-col md:flex-row",
        )}
      >
        <section
          aria-label="Участники"
          className={cn(
            "grid min-h-0 min-w-0 gap-3",
            code
              ? "h-28 shrink-0 auto-cols-fr grid-flow-col md:h-auto md:w-[26%] md:auto-rows-fr md:grid-flow-row"
              : people.length > 1
                ? "flex-1 auto-rows-fr md:grid-cols-2"
                : "flex-1",
            full && "hidden",
            share && !code && "md:grid-cols-[3fr_1fr]",
          )}
        >
          {share && (
            <div className="relative min-h-0 bg-black md:row-span-2">
              <VideoTrack
                trackRef={share}
                className="absolute size-full object-contain"
              />
            </div>
          )}
          {people.map((p, i) => {
            const track = tracks.find(
              (t) => t.source === Track.Source.Camera && t.participant === p,
            );
            const name = p.isLocal
              ? "Вы"
              : "Собеседник" + (people.length > 2 ? " " + (i + 1) : "");
            return (
              <div
                key={p.identity}
                className={cn(
                  "relative grid min-h-0 place-items-center overflow-hidden rounded-2xl bg-[#232734]",
                  p.isSpeaking && "ring-2 ring-blue-400",
                )}
              >
                {track && p.isCameraEnabled ? (
                  <VideoTrack
                    trackRef={track}
                    className={cn(
                      "absolute inset-0 size-full object-contain",
                      p.isLocal && "-scale-x-100",
                    )}
                  />
                ) : (
                  <div className="grid size-12 place-items-center rounded-full bg-indigo-400 text-xl font-bold text-slate-950 sm:size-20">
                    {name[0]}
                  </div>
                )}
                <div className="absolute bottom-2 left-2 flex items-center gap-2 rounded-lg bg-black/50 px-3 py-1 text-xs">
                  {!p.isMicrophoneEnabled && <MicOff size={14} />}
                  {name}
                </div>
              </div>
            );
          })}
        </section>
        <section
          hidden={!code}
          className="dark min-h-0 min-w-0 flex-1 overflow-auto rounded-2xl bg-[#171b25] p-4 text-white"
        >
          <div className="mb-3 flex items-center justify-between">
            <span className="flex items-center gap-2 text-sm font-semibold">
              <CodeXml size={18} /> Совместный редактор
            </span>
            <button
              aria-label={full ? "Показать камеры" : "Развернуть редактор"}
              className="cursor-pointer rounded-lg p-2 hover:bg-white/10"
              onClick={() => setFull(!full)}
            >
              {full ? <Minimize size={18} /> : <Maximize size={18} />}
            </button>
          </div>
          {children}
        </section>
      </div>
      <RoomAudioRenderer />
      <StartAudio label="Включить звук" />
      <div className="flex flex-wrap justify-center gap-2">
        {(
          [
            [Track.Source.Microphone, "Микрофон", Mic],
            [Track.Source.Camera, "Камера", Video],
            [Track.Source.ScreenShare, "Экран", MonitorUp],
          ] as const
        ).map(([source, label, Icon]) => (
          <TrackToggle
            key={source}
            title={label}
            aria-label={label}
            source={source}
            showIcon={false}
            className={cn(control, "data-[lk-enabled=true]:bg-blue-600")}
          >
            <Icon />
            <span className="hidden lg:inline">{label}</span>
          </TrackToggle>
        ))}
        <button
          aria-pressed={code}
          aria-label="Лайвкодинг"
          className={cn(control, code && "bg-indigo-500")}
          onClick={() => {
            setFull(false);
            setCode(!code);
          }}
        >
          <CodeXml />
          <span className="hidden sm:inline">Лайвкодинг</span>
        </button>
        <button
          aria-label="Выйти из звонка"
          className={cn(control, "bg-red-600 hover:bg-red-500")}
          onClick={leave}
        >
          <PhoneOff />
          <span className="hidden md:inline">Выйти</span>
        </button>
      </div>
    </div>
  );
}

export default function InterviewCall({
  endpoint,
  title,
  subtitle,
  children,
  after,
}: {
  endpoint: string;
  title: string;
  subtitle: string;
  children: ReactNode;
  after?: ReactNode;
}) {
  const user = useSessionQuery().data?.user;
  const [audio, setAudio] = useState(false),
    [video, setVideo] = useState(false);
  const [error, setError] = useState("");
  const join = useMutation({
    mutationFn: async () => {
      const result = await bffFetch<
        Connection | { access: { serverUrl: string; participantToken: string } }
      >(endpoint, { json: {} });
      return "access" in result
        ? {
            url: result.access.serverUrl,
            token: result.access.participantToken,
          }
        : result;
    },
  });
  const leave = () => {
    join.reset();
    setVideo(false);
    setAudio(false);
  };
  if (join.data)
    return (
      <LiveKitRoom
        className="h-dvh bg-[#10131a] text-white"
        serverUrl={join.data.url}
        token={join.data.token}
        audio={audio}
        video={video}
        onDisconnected={leave}
        onError={() => {
          setError("Проверьте соединение и доступ к устройствам.");
          leave();
        }}
      >
        <Stage title={title} leave={leave}>
          {children}
        </Stage>
      </LiveKitRoom>
    );
  return (
    <main className="flex min-h-dvh flex-col bg-[#10131a] px-5 py-6 text-white sm:px-12">
      <header className="flex items-center justify-between">
        <Link
          className="flex items-center gap-3 text-xl font-semibold"
          href="/"
        >
          <span className="grid size-10 place-items-center rounded-xl bg-blue-600">
            <Video size={22} />
          </span>
          Careeria
        </Link>
        <span className="text-sm text-slate-300">{user?.displayName}</span>
      </header>
      <div className="mx-auto my-auto grid w-full max-w-6xl items-center gap-8 py-8 lg:grid-cols-[1.65fr_1fr] lg:gap-16">
        <div>
          <Preview
            key={String(video) + String(audio)}
            name={user?.displayName || "Вы"}
            video={video}
            audio={audio}
          />
          <div className="mt-4 flex justify-center gap-3">
            {(
              [
                [audio, setAudio, Mic, MicOff, "Микрофон"],
                [video, setVideo, Video, VideoOff, "Камера"],
              ] as const
            ).map(([on, set, On, Off, label]) => (
              <button
                key={label}
                className={cn(control, on && "bg-blue-600")}
                aria-pressed={on}
                onClick={() => set(!on)}
              >
                {on ? <On /> : <Off />}
                {label}
              </button>
            ))}
          </div>
        </div>
        <div className="space-y-5">
          <p className="text-sm text-blue-300">{subtitle}</p>
          <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
            {title}
          </h1>
          <p className="leading-relaxed text-slate-300">
            Проверьте камеру и микрофон. До входа в комнату вас никто не видит и
            не слышит. Можно подключиться без камеры.
          </p>
          <Button
            className="h-12 w-full rounded-full bg-blue-600 text-base text-white hover:bg-blue-500"
            disabled={join.isPending}
            onClick={() => {
              setError("");
              join.mutate();
            }}
          >
            {join.isPending ? "Подключение…" : "Подключиться к комнате"}
            <ArrowRight />
          </Button>
          {(join.error || error) && (
            <p role="alert" className="text-rose-300">
              {join.error?.message || error}
            </p>
          )}
          <p className="flex gap-2 text-sm leading-relaxed text-slate-400">
            <ShieldCheck className="shrink-0" size={18} />В комнате можно
            показать экран и открыть совместный редактор. Сохраните нужный код
            до выхода последнего участника.
          </p>
          {after}
        </div>
      </div>
    </main>
  );
}
