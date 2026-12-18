"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Centrifuge } from "centrifuge";

export interface RealtimeEventMessage<TPayload = unknown> {
  channel: string;
  type: string;
  payload: TPayload;
  sentAt: string;
}

/**
 * Dual-transport Realtime Client (C4 L3: "Клиенты событий и медиа"):
 * Connects to Centrifugo over WebSocket when NEXT_PUBLIC_CENTRIFUGO_WS_URL is set,
 * and bridges events across browser tabs via BroadcastChannel for instant zero-config live sync.
 */
export function useRealtimeChannel<TPayload = unknown>(
  channelName: string,
  onEvent?: (msg: RealtimeEventMessage<TPayload>) => void,
) {
  const [connected, setConnected] = useState(
    () => typeof BroadcastChannel !== "undefined",
  );
  const [transport, setTransport] = useState<"centrifugo" | "broadcast">(
    "broadcast",
  );
  const bcRef = useRef<BroadcastChannel | null>(null);
  const onEventRef = useRef(onEvent);
  useEffect(() => {
    onEventRef.current = onEvent;
  }, [onEvent]);

  useEffect(() => {
    const wsUrl = process.env.NEXT_PUBLIC_CENTRIFUGO_WS_URL;
    let centrifuge: Centrifuge | null = null;

    if (typeof BroadcastChannel !== "undefined") {
      const bc = new BroadcastChannel(`careeria:${channelName}`);
      bc.onmessage = (ev: MessageEvent<RealtimeEventMessage<TPayload>>) => {
        onEventRef.current?.(ev.data);
      };
      bcRef.current = bc;
    }

    if (wsUrl) {
      try {
        centrifuge = new Centrifuge(wsUrl);
        centrifuge.on("connected", () => {
          setConnected(true);
          setTransport("centrifugo");
        });
        const sub = centrifuge.newSubscription(channelName);
        sub.on("publication", (ctx) => {
          onEventRef.current?.({
            channel: channelName,
            type: "publication",
            payload: ctx.data as TPayload,
            sentAt: new Date().toISOString(),
          });
        });
        sub.subscribe();
        centrifuge.connect();
      } catch {
        centrifuge?.disconnect();
      }
    }

    return () => {
      bcRef.current?.close();
      bcRef.current = null;
      centrifuge?.disconnect();
    };
  }, [channelName]);

  const publishLocal = useCallback(
    (type: string, payload: TPayload) => {
      const packet: RealtimeEventMessage<TPayload> = {
        channel: channelName,
        type,
        payload,
        sentAt: new Date().toISOString(),
      };
      bcRef.current?.postMessage(packet);
    },
    [channelName],
  );

  return { connected, transport, publishLocal };
}

/**
 * Browser WebRTC Local Media Preview Hook for Video Interviews (LiveKit / WebRTC)
 */
export function useLocalMediaPreview() {
  const [stream, setStream] = useState<MediaStream | null>(null);
  const [micEnabled, setMicEnabled] = useState(true);
  const [camEnabled, setCamEnabled] = useState(true);
  const [displayStream, setDisplayStream] = useState<MediaStream | null>(null);
  const displayRef = useRef<MediaStream | null>(null);
  const [deviceStatus, setDeviceStatus] = useState<
    "idle" | "granted" | "simulated"
  >("simulated");
  const streamRef = useRef<MediaStream | null>(null);

  const requestHardwareDevices = useCallback(async () => {
    if (
      typeof navigator === "undefined" ||
      !navigator.mediaDevices?.getUserMedia
    ) {
      setDeviceStatus("simulated");
      return false;
    }
    try {
      const media = await navigator.mediaDevices.getUserMedia({
        video: true,
        audio: true,
      });
      streamRef.current?.getTracks().forEach((t) => t.stop());
      streamRef.current = media;
      setStream(media);
      setDeviceStatus("granted");
      setCamEnabled(true);
      setMicEnabled(true);
      return true;
    } catch {
      setDeviceStatus("simulated");
      return false;
    }
  }, []);

  const toggleMic = useCallback(() => {
    setMicEnabled((prev) => {
      const next = !prev;
      streamRef.current?.getAudioTracks().forEach((t) => {
        t.enabled = next;
      });
      return next;
    });
  }, []);

  const toggleCam = useCallback(() => {
    setCamEnabled((prev) => {
      const next = !prev;
      streamRef.current?.getVideoTracks().forEach((t) => {
        t.enabled = next;
      });
      return next;
    });
  }, []);

  const stopSharing = useCallback(() => {
    displayRef.current?.getTracks().forEach((t) => t.stop());
    displayRef.current = null;
    setDisplayStream(null);
  }, []);
  const toggleScreenShare = useCallback(async () => {
    if (displayRef.current) {
      stopSharing();
      return true;
    }
    try {
      const display = await navigator.mediaDevices.getDisplayMedia({
        video: true,
        audio: false,
      });
      displayRef.current = display;
      display
        .getVideoTracks()[0]
        .addEventListener("ended", stopSharing, { once: true });
      setDisplayStream(display);
      return true;
    } catch {
      return false;
    }
  }, [stopSharing]);

  const stopDevices = useCallback(() => {
    streamRef.current?.getTracks().forEach((t) => t.stop());
    streamRef.current = null;
    setStream(null);
    stopSharing();
  }, [stopSharing]);

  useEffect(() => {
    return () => {
      displayRef.current?.getTracks().forEach((t) => t.stop());
      streamRef.current?.getTracks().forEach((t) => t.stop());
    };
  }, []);

  return {
    stream,
    micEnabled,
    camEnabled,
    screenSharing: !!displayStream,
    displayStream,
    deviceStatus,
    requestHardwareDevices,
    toggleMic,
    toggleCam,
    toggleScreenShare,
    stopDevices,
  };
}
