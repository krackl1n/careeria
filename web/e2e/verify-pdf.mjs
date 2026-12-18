import { spawnSync } from "node:child_process";
import assert from "node:assert/strict";
import { mkdtempSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

export function verifyPdf(bytes) {
  const match = /\/ByteRange\s*\[0 (\d+) (\d+) (\d+)\]/.exec(
    bytes.toString("latin1"),
  );
  assert(match, "Signed PDF required");
  const [start, end, length] = match.slice(1).map(Number);
  assert.equal(end + length, bytes.length);
  const cms = Buffer.from(
    bytes.subarray(start + 1, end - 1).toString("ascii"),
    "hex",
  );
  const data = Buffer.concat([bytes.subarray(0, start), bytes.subarray(end)]);
  const dir = mkdtempSync(join(tmpdir(), "careeria-verify-"));
  try {
    const verify = () => {
      const cert = "../.local/workspace/offer.crt";
      writeFileSync(join(dir, "content"), data, { mode: 0o600 });
      return spawnSync(
        "openssl",
        [
          "cms",
          "-verify",
          "-binary",
          "-inform",
          "DER",
          "-content",
          join(dir, "content"),
          "-nointern",
          "-certfile",
          cert,
          "-CAfile",
          cert,
          "-purpose",
          "any",
          "-out",
          "/dev/null",
        ],
        { input: cms },
      ).status;
    };
    assert.equal(verify(), 0, "Invalid CMS signature");
    data[10] ^= 1;
    assert.notEqual(verify(), 0, "Changed bytes must not validate");
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}
