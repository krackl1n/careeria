"use client";
import { useEffect, useRef } from "react";

export function Particles({ step, paused }: { step: number; paused: boolean }) {
  const canvas = useRef<HTMLCanvasElement>(null);

  const angle = useRef(0);
  useEffect(() => {
    const el = canvas.current!,
      ctx = el.getContext("2d")!;
    const reduced = matchMedia("(prefers-reduced-motion: reduce)");
    let frame = 0,
      visible = false,
      w = 0,
      h = 0,
      px = 0,
      py = 0,
      last = 0;
    const tau = Math.PI * 2;
    // Sweep elliptical strands around a trefoil. Project each sample by depth.
    const dots = Array.from({ length: 210 }, (_, i) => {
      const t = (tau * i) / 210;
      return Array.from({ length: 32 }, (_, j) => {
        const b = (tau * j) / 32 + t * 2;
        const r = 2 + 0.82 * Math.cos(3 * t) + 0.47 * Math.cos(b);
        return {
          x: r * Math.cos(2 * t),
          y: r * Math.sin(2 * t),
          z: 1.04 * Math.sin(3 * t) + 0.47 * Math.sin(b),
          tone: Math.floor(i / 52.5),
          a: 0.72 + 0.25 * Math.sin(b),
        };
      });
    }).flat();
    function draw(now: number) {
      const still = paused || reduced.matches || !visible;
      if (!still) angle.current += Math.min(40, now - last) * 0.00014;
      last = now;
      ctx.clearRect(0, 0, w, h);
      const a = angle.current + px * 0.4,
        b = 0.56 + Math.sin(angle.current) * 0.24 + py * 0.3;
      const ca = Math.cos(a),
        sa = Math.sin(a),
        cb = Math.cos(b),
        sb = Math.sin(b);
      const size = Math.min(w, h);
      const colors = ["#9bc7ff", "#7193ff", "#5384f5", "#bfcfff"];
      for (const p of dots) {
        const x = p.x * ca - p.y * sa,
          y = p.x * sa + p.y * ca;
        const depth = y * sb + p.z * cb;
        const scale = (size * 0.133) / (1 - depth * 0.09);
        ctx.globalAlpha = (0.59 + depth * 0.135) * p.a;
        ctx.fillStyle = p.tone === step ? "#acffd4" : colors[p.tone];
        ctx.beginPath();
        ctx.arc(
          w * 0.5 + x * scale,
          h * 0.51 + (y * cb - p.z * sb) * scale,
          scale * 0.021,
          0,
          tau,
        );
        ctx.fill();
      }
      if (!still) frame = requestAnimationFrame(draw);
    }
    function refresh() {
      cancelAnimationFrame(frame);
      draw(performance.now());
    }
    function pointer(e: PointerEvent) {
      const r = el.getBoundingClientRect();
      px = (e.clientX - r.left) / r.width - 0.5;
      py = (e.clientY - r.top) / r.height - 0.5;
    }
    const resize = new ResizeObserver(() => {
      const d = Math.min(devicePixelRatio, 2);
      w = el.clientWidth;
      h = el.clientHeight;
      el.width = w * d;
      el.height = h * d;
      ctx.setTransform(d, 0, 0, d, 0, 0);
      refresh();
    });
    const observer = new IntersectionObserver((entries) => {
      visible = entries[0].isIntersecting;
      refresh();
    });
    resize.observe(el);
    observer.observe(el);
    el.addEventListener("pointermove", pointer);
    reduced.addEventListener("change", refresh);
    return () => {
      cancelAnimationFrame(frame);
      resize.disconnect();
      observer.disconnect();
      el.removeEventListener("pointermove", pointer);
      reduced.removeEventListener("change", refresh);
    };
  }, [paused, step]);
  return <canvas aria-hidden ref={canvas} className="aspect-square w-full" />;
}
