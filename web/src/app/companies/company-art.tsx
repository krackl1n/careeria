import type { Vacancy } from "@/domain/types";

function Coast() {
  return (
    <>
      <path fill="#a2e3ff" d="M0 0h480v152H0z" />
      <circle cx="323" cy="58" r="42" fill="#ffefae" />
      <path
        fill="#65b7de"
        d="M0 30 88 47 127 69 158 61 227 89 339 80 428 52 480 56V152H0"
      />
      <path
        fill="#296bb3"
        d="M0 41 80 65 113 88 166 100 280 109 396 82 480 63V152H0"
      />
      <path fill="#148cbf" d="M0 98H480V152H0z" />
      <path fill="#79e3dc" d="m0 112 282-6L80 121l400 6v25H0" />
      <path
        fill="#125897"
        d="M0 74q62 8 103 34l-75 7 125 9L0 139M480 115q-142 6-237 37h237"
      />
      <path d="M296 107h73l-11 8h-52z" fill="#103567" />
      <path d="M337 34v69h-37z" fill="white" />
      <path d="M341 48v55h27z" fill="#ff7945" />
      <path
        d="M218 30q6-3 10 3 2-7 9-7m8 15q5-2 8 2 2-5 7-5"
        fill="none"
        stroke="#154879"
        strokeWidth="2"
      />
    </>
  );
}
function Garden() {
  return (
    <>
      <rect width="480" height="152" fill="#dbeab2" />
      <circle cx="278" cy="67" r="48" fill="#fff5c8" />
      {[0, 1, 2, 3, 4, 5, 6].map((n) => (
        <g
          key={n}
          transform={`translate(${n * 83 - 18} 180) rotate(${[-22, -34, 24, -15, 36, 21, -24][n]}) scale(${[1, 1.35, 1.15, 0.85, 1.2, 1.6, 1][n]})`}
        >
          <path
            d="M0 0Q-69-81 0-151Q71-72 0 0"
            fill={["#08705d", "#429049", "#075853"][n % 3]}
          />
          <path
            d="M0 0V-130M0-51l29-30M0-75l-25-25M0-95l18-18M0-26l-27-30"
            stroke="#bce58a"
            strokeWidth="1.5"
            fill="none"
          />
        </g>
      ))}
      {[78, 386, 285].map((x, i) => (
        <g key={x} transform={`translate(${x} ${[74, 48, 128][i]})`}>
          {[0, 60, 120].map((a) => (
            <ellipse
              key={a}
              transform={`rotate(${a})`}
              rx="10"
              ry="25"
              fill={i === 2 ? "#ff996a" : "#fff7dd"}
            />
          ))}
          <circle r="7" fill="#f3a927" />
        </g>
      ))}
    </>
  );
}
function Sound() {
  return (
    <>
      <rect width="480" height="152" fill="#432754" />
      {[0, 1, 2].map((n) => (
        <g key={n} fill={["#7957a2", "#fb887d", "#ffdda9"][n]}>
          {Array.from({ length: 60 }, (_, i) => {
            const h =
              6 +
              Math.pow(Math.sin(i * 0.155 + n * 1.6), 4) *
                (119 - 36 * n) *
                (0.7 + 0.3 * Math.cos(0.51 * i));
            return (
              <rect
                key={i}
                x={i * 8 + 1}
                y={(152 - h) / 2}
                width="6"
                height={h}
                rx="3"
              />
            );
          })}
        </g>
      ))}
    </>
  );
}
function Orbit() {
  return (
    <>
      <rect width="480" height="152" fill="#16275e" />
      {Array.from({ length: 44 }, (_, i) => (
        <circle
          key={i}
          cx={(i * 137) % 480}
          cy={(i * i * 31) % 151}
          r={i % 4 === 0 ? 1.6 : 0.8}
          fill="white"
        />
      ))}
      <g transform="rotate(-16 283 80)">
        {[125, 170, 215].map((rx) => (
          <ellipse
            key={rx}
            cx="283"
            cy="80"
            rx={rx}
            ry={rx / 4}
            fill="none"
            stroke="#96b7fd"
          />
        ))}
        <circle cx="283" cy="80" r="61" fill="#627df9" />
        <path d="M255 26A61 61 0 0 1 338 106Q260 111 255 26" fill="#b5d7ff" />
        <path
          d="M158 80a125 31 0 0 0 250 0"
          fill="none"
          stroke="white"
          strokeWidth="3"
        />
        <circle cx="152" cy="107" r="10" fill="#ffa368" />
      </g>
    </>
  );
}
function City({ night }: { night: boolean }) {
  return (
    <>
      <rect width="480" height="152" fill={night ? "#424584" : "#ffcb94"} />
      <circle cx="325" cy="60" r="39" fill="#fff2bc" />
      {[0, 1].map((n) => (
        <g
          key={n}
          fill={night ? ["#7675bc", "#212953"][n] : ["#f48b64", "#944154"][n]}
        >
          {Array.from({ length: 14 }, (_, i) => (
            <g
              key={i}
              transform={`translate(${i * 39 - 19 + n * 14} ${28 + n * 54 + ((i * 79) % 63)})`}
            >
              <rect width="36" height="130" />
              {Array.from({ length: 6 }, (_, j) => (
                <path
                  key={j}
                  stroke={night ? "#ffdb98" : "#ffe7c2"}
                  strokeWidth="3"
                  strokeDasharray="5 6"
                  d={`M5 ${10 + j * 10}h26`}
                />
              ))}
            </g>
          ))}
        </g>
      ))}
      <path d="M0 150 480 95" stroke="#172747" strokeWidth="11" />
      <g transform="translate(203 95) rotate(-6.5)">
        <path d="M0 0H142Q169 0 185 28H0" fill="#ffeed2" />
        <path
          d="M4 13H150"
          stroke="#24486c"
          strokeWidth="10"
          strokeDasharray="15 5"
        />
      </g>
    </>
  );
}
function Lines({ warm }: { warm: boolean }) {
  return (
    <>
      <rect width="480" height="152" fill={warm ? "#ffeac4" : "#ceede7"} />
      <circle cx="330" cy="68" r="47" fill={warm ? "#fc9247" : "#ffcd58"} />
      {Array.from({ length: 23 }, (_, i) => (
        <path
          key={i}
          d={`M-8 ${80 + i * 4}Q95 ${-45 + i * 9} 208 ${73 + i * 5}T490 ${26 + i * 7}`}
          fill="none"
          stroke={
            (warm
              ? ["#f1683f", "#ad3b38", "#782732"]
              : ["#209c8c", "#176879", "#123d53"])[Math.floor(i / 8)]
          }
          strokeWidth="4"
        />
      ))}
    </>
  );
}
function illustration(job: Vacancy) {
  switch (job.companyName) {
    case "Волна":
      return <Coast />;
    case "Листва":
      return <Garden />;
    case "Мастерская речи":
      return <Sound />;
    case "Орбита данных":
      return <Orbit />;
    case "Пульс города":
      return <City night />;
    case "Меридиан":
      return <City night={false} />;
    case "Тёплый свет":
      return <Lines warm />;
    case "Ясный счёт":
      return <Lines warm={false} />;
    default:
      return (
        <Lines
          warm={job.companyId.charCodeAt(job.companyId.length - 1) % 2 === 0}
        />
      );
  }
}
export function CompanyArt({ job }: { job: Vacancy }) {
  return (
    <div className="relative">
      <div className="overflow-hidden">
        <svg
          viewBox="0 0 480 152"
          aria-hidden="true"
          className="block w-full motion-safe:transition-transform motion-safe:duration-300 motion-safe:group-hover:scale-[1.025]"
        >
          {illustration(job)}
        </svg>
      </div>
      <div
        aria-hidden
        className="relative ml-5 -mt-8 grid size-16 place-items-center rounded-2xl border-4 border-card bg-slate-900 text-2xl font-semibold text-white dark:bg-slate-100 dark:text-slate-900"
      >
        {job.companyCode}
      </div>
    </div>
  );
}
