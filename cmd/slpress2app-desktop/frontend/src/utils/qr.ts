// Lightweight zero-dependency ISO/IEC 18004 QR Code encoder (Byte mode, EC Level L, Versions 1-15).
// Supports up to 520 UTF-8 bytes (Expo Go LAN URLs & long signed EAS artifact download URLs) with zero npm dependencies.

interface VersionSpec {
  version: number;
  size: number;
  dataCodewords: number;
  ecPerBlock: number;
  blocks1: number;
  dataPerBlock1: number;
  blocks2: number;
  dataPerBlock2: number;
  align: number[];
}

// ISO/IEC 18004 Table 9 — EC Level L specs for Versions 1..15 (up to 520 UTF-8 bytes cleanly).
const VERSIONS: VersionSpec[] = [
  { version: 1, size: 21, dataCodewords: 19, ecPerBlock: 7, blocks1: 1, dataPerBlock1: 19, blocks2: 0, dataPerBlock2: 0, align: [] },
  { version: 2, size: 25, dataCodewords: 34, ecPerBlock: 10, blocks1: 1, dataPerBlock1: 34, blocks2: 0, dataPerBlock2: 0, align: [6, 18] },
  { version: 3, size: 29, dataCodewords: 55, ecPerBlock: 15, blocks1: 1, dataPerBlock1: 55, blocks2: 0, dataPerBlock2: 0, align: [6, 22] },
  { version: 4, size: 33, dataCodewords: 80, ecPerBlock: 20, blocks1: 1, dataPerBlock1: 80, blocks2: 0, dataPerBlock2: 0, align: [6, 26] },
  { version: 5, size: 37, dataCodewords: 108, ecPerBlock: 26, blocks1: 1, dataPerBlock1: 108, blocks2: 0, dataPerBlock2: 0, align: [6, 30] },
  { version: 6, size: 41, dataCodewords: 136, ecPerBlock: 18, blocks1: 2, dataPerBlock1: 68, blocks2: 0, dataPerBlock2: 0, align: [6, 34] },
  { version: 7, size: 45, dataCodewords: 156, ecPerBlock: 20, blocks1: 2, dataPerBlock1: 78, blocks2: 0, dataPerBlock2: 0, align: [6, 22, 38] },
  { version: 8, size: 49, dataCodewords: 194, ecPerBlock: 24, blocks1: 2, dataPerBlock1: 97, blocks2: 0, dataPerBlock2: 0, align: [6, 24, 42] },
  { version: 9, size: 53, dataCodewords: 232, ecPerBlock: 30, blocks1: 2, dataPerBlock1: 116, blocks2: 0, dataPerBlock2: 0, align: [6, 26, 46] },
  { version: 10, size: 57, dataCodewords: 274, ecPerBlock: 18, blocks1: 2, dataPerBlock1: 68, blocks2: 2, dataPerBlock2: 69, align: [6, 28, 50] },
  { version: 11, size: 61, dataCodewords: 324, ecPerBlock: 20, blocks1: 4, dataPerBlock1: 81, blocks2: 0, dataPerBlock2: 0, align: [6, 30, 54] },
  { version: 12, size: 65, dataCodewords: 370, ecPerBlock: 24, blocks1: 2, dataPerBlock1: 92, blocks2: 2, dataPerBlock2: 93, align: [6, 32, 58] },
  { version: 13, size: 69, dataCodewords: 428, ecPerBlock: 26, blocks1: 4, dataPerBlock1: 107, blocks2: 0, dataPerBlock2: 0, align: [6, 34, 62] },
  { version: 14, size: 73, dataCodewords: 461, ecPerBlock: 30, blocks1: 3, dataPerBlock1: 115, blocks2: 1, dataPerBlock2: 116, align: [6, 26, 46, 66] },
  { version: 15, size: 77, dataCodewords: 523, ecPerBlock: 22, blocks1: 5, dataPerBlock1: 87, blocks2: 1, dataPerBlock2: 88, align: [6, 26, 48, 70] }
];

// GF(256) exp/log tables with primitive polynomial 0x11D
const GF_EXP = new Uint8Array(512);
const GF_LOG = new Uint8Array(256);
(() => {
  let x = 1;
  for (let i = 0; i < 255; i++) {
    GF_EXP[i] = x;
    GF_LOG[x] = i;
    x <<= 1;
    if (x & 0x100) x ^= 0x11d;
  }
  for (let i = 255; i < 512; i++) GF_EXP[i] = GF_EXP[i - 255];
})();

function gfMul(a: number, b: number): number {
  return a === 0 || b === 0 ? 0 : GF_EXP[GF_LOG[a] + GF_LOG[b]];
}

function rsGeneratorPoly(degree: number): number[] {
  let poly = [1];
  for (let i = 0; i < degree; i++) {
    const next = new Array<number>(poly.length + 1).fill(0);
    const factor = GF_EXP[i];
    for (let j = 0; j < poly.length; j++) {
      next[j] ^= poly[j];
      next[j + 1] ^= gfMul(poly[j], factor);
    }
    poly = next;
  }
  return poly;
}

function rsEncode(data: number[], ecLen: number): number[] {
  const gen = rsGeneratorPoly(ecLen);
  const rem = new Array<number>(ecLen).fill(0);
  for (const byte of data) {
    const factor = byte ^ rem.shift()!;
    rem.push(0);
    if (factor !== 0) {
      for (let i = 0; i < ecLen; i++) {
        rem[i] ^= gfMul(gen[i + 1], factor);
      }
    }
  }
  return rem;
}

export function encodeFormatBits(mask: number): number {
  // EC Level L = 01 (binary)
  const data = (0b01 << 3) | (mask & 0b111);
  let rem = data << 10;
  const gen = 0b10100110111;
  for (let bit = 14; bit >= 10; bit--) {
    if ((rem >> bit) & 1) rem ^= gen << (bit - 10);
  }
  return ((data << 10) | rem) ^ 0b101010000010010;
}

export function encodeVersionBits(version: number): number {
  // BCH(18, 6) with generator polynomial x^12 + x^11 + x^10 + x^9 + x^8 + x^5 + x^2 + 1 (0x1F25)
  let rem = version << 12;
  const gen = 0x1f25;
  for (let bit = 17; bit >= 12; bit--) {
    if ((rem >> bit) & 1) rem ^= gen << (bit - 12);
  }
  return (version << 12) | rem;
}

function maskBit(mask: number, r: number, c: number): boolean {
  switch (mask) {
    case 0: return (r + c) % 2 === 0;
    case 1: return r % 2 === 0;
    case 2: return c % 3 === 0;
    case 3: return (r + c) % 3 === 0;
    case 4: return (Math.floor(r / 2) + Math.floor(c / 3)) % 2 === 0;
    case 5: return ((r * c) % 2) + ((r * c) % 3) === 0;
    case 6: return (((r * c) % 2) + ((r * c) % 3)) % 2 === 0;
    default: return (((r + c) % 2) + ((r * c) % 3)) % 2 === 0;
  }
}

export function generateQRMatrix(text: string): boolean[][] {
  if (!text) return [];
  const bytes = Array.from(new TextEncoder().encode(text));
  const spec = VERSIONS.find((v) => {
    const countBits = v.version >= 10 ? 16 : 8;
    const neededBits = 4 + countBits + bytes.length * 8;
    return neededBits <= v.dataCodewords * 8;
  });
  // Never silently truncate oversized URLs (> 520 UTF-8 bytes) into broken links.
  if (!spec) {
    return [];
  }

  const countBits = spec.version >= 10 ? 16 : 8;

  // Build bit buffer: 4-bit Byte mode (0100) + 8-bit/16-bit char count + payload + terminator + padding
  const bits: number[] = [];
  const pushBits = (val: number, len: number) => {
    for (let i = len - 1; i >= 0; i--) bits.push((val >> i) & 1);
  };
  pushBits(0b0100, 4);
  pushBits(bytes.length, countBits);
  for (const b of bytes) pushBits(b, 8);

  const maxBits = spec.dataCodewords * 8;
  for (let i = 0; i < 4 && bits.length < maxBits; i++) bits.push(0);
  while (bits.length % 8 !== 0) bits.push(0);

  const dataCW: number[] = [];
  for (let i = 0; i < bits.length; i += 8) {
    let byte = 0;
    for (let b = 0; b < 8; b++) byte = (byte << 1) | bits[i + b];
    dataCW.push(byte);
  }
  const padBytes = [0xec, 0x11];
  for (let p = 0; dataCW.length < spec.dataCodewords; p++) {
    dataCW.push(padBytes[p % 2]);
  }

  // Split into Group 1 + Group 2 RS blocks, compute EC codewords, and interleave per ISO/IEC 18004
  const dataBlocks: number[][] = [];
  const ecBlocks: number[][] = [];
  let offset = 0;
  for (let b = 0; b < spec.blocks1; b++) {
    const slice = dataCW.slice(offset, offset + spec.dataPerBlock1);
    offset += spec.dataPerBlock1;
    dataBlocks.push(slice);
    ecBlocks.push(rsEncode(slice, spec.ecPerBlock));
  }
  for (let b = 0; b < spec.blocks2; b++) {
    const slice = dataCW.slice(offset, offset + spec.dataPerBlock2);
    offset += spec.dataPerBlock2;
    dataBlocks.push(slice);
    ecBlocks.push(rsEncode(slice, spec.ecPerBlock));
  }

  const maxDataLen = Math.max(spec.dataPerBlock1, spec.dataPerBlock2);
  const allCodewords: number[] = [];
  for (let i = 0; i < maxDataLen; i++) {
    for (let b = 0; b < dataBlocks.length; b++) {
      if (i < dataBlocks[b].length) {
        allCodewords.push(dataBlocks[b][i]);
      }
    }
  }
  for (let i = 0; i < spec.ecPerBlock; i++) {
    for (let b = 0; b < ecBlocks.length; b++) {
      allCodewords.push(ecBlocks[b][i]);
    }
  }

  // Initialize module & reserved function grids
  const n = spec.size;
  const base: boolean[][] = Array.from({ length: n }, () => Array(n).fill(false));
  const isFunc: boolean[][] = Array.from({ length: n }, () => Array(n).fill(false));

  const setFunc = (r: number, c: number, val: boolean) => {
    if (r >= 0 && r < n && c >= 0 && c < n) {
      base[r][c] = val;
      isFunc[r][c] = true;
    }
  };

  // Finder patterns + separators
  const drawFinder = (r0: number, c0: number) => {
    for (let dr = -1; dr <= 7; dr++) {
      for (let dc = -1; dc <= 7; dc++) {
        const r = r0 + dr;
        const c = c0 + dc;
        const inOuter = dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6;
        const onRing = inOuter && (dr === 0 || dr === 6 || dc === 0 || dc === 6);
        const inCore = dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4;
        setFunc(r, c, onRing || inCore);
      }
    }
  };
  drawFinder(0, 0);
  drawFinder(0, n - 7);
  drawFinder(n - 7, 0);

  // Timing patterns
  for (let i = 8; i < n - 8; i++) {
    setFunc(6, i, i % 2 === 0);
    setFunc(i, 6, i % 2 === 0);
  }

  // Alignment patterns (Version 2+, skipping only the 3 finder corners)
  for (const ar of spec.align) {
    for (const ac of spec.align) {
      const isFinderCorner =
        (ar <= 8 && ac <= 8) ||
        (ar <= 8 && ac >= n - 9) ||
        (ar >= n - 9 && ac <= 8);
      if (isFinderCorner) continue;
      for (let dr = -2; dr <= 2; dr++) {
        for (let dc = -2; dc <= 2; dc++) {
          const onEdge = Math.max(Math.abs(dr), Math.abs(dc)) === 2;
          setFunc(ar + dr, ac + dc, onEdge || (dr === 0 && dc === 0));
        }
      }
    }
  }

  // Reserve format info strips + fixed dark module
  for (let i = 0; i <= 8; i++) {
    if (i !== 6) {
      setFunc(8, i, false);
      setFunc(i, 8, false);
    }
  }
  for (let i = 0; i < 8; i++) {
    setFunc(8, n - 1 - i, false);
    setFunc(n - 1 - i, 8, false);
  }
  setFunc(n - 8, 8, true);

  // Version information strips (18-bit BCH(18,6)) for Versions 7..15
  if (spec.version >= 7) {
    const verBits = encodeVersionBits(spec.version);
    for (let i = 0; i < 18; i++) {
      const bit = ((verBits >> i) & 1) === 1;
      const a = Math.floor(i / 3);
      const b = n - 11 + (i % 3);
      setFunc(a, b, bit);
      setFunc(b, a, bit);
    }
  }

  // Place data bits in classic 2-column upward/downward zigzag
  let bitIdx = 0;
  const totalBits = allCodewords.length * 8;
  for (let right = n - 1; right >= 1; right -= 2) {
    if (right === 6) right = 5;
    const upward = ((right + 1) & 2) === 0;
    for (let vert = 0; vert < n; vert++) {
      const r = upward ? n - 1 - vert : vert;
      for (let dx = 0; dx < 2; dx++) {
        const c = right - dx;
        if (isFunc[r][c]) continue;
        let bit = false;
        if (bitIdx < totalBits) {
          bit = ((allCodewords[bitIdx >> 3] >> (7 - (bitIdx & 7))) & 1) === 1;
          bitIdx++;
        }
        base[r][c] = bit;
      }
    }
  }

  // Pick mask 0..7 with lowest run/balance penalty
  let bestGrid = base;
  let bestScore = Number.POSITIVE_INFINITY;
  const fmtCoordsA: Array<[number, number]> = [
    [8, 0], [8, 1], [8, 2], [8, 3], [8, 4], [8, 5], [8, 7], [8, 8],
    [7, 8], [5, 8], [4, 8], [3, 8], [2, 8], [1, 8], [0, 8]
  ];
  for (let mask = 0; mask < 8; mask++) {
    const g = base.map((row, r) => row.map((v, c) => (isFunc[r][c] ? v : v !== maskBit(mask, r, c))));
    const fmt = encodeFormatBits(mask);
    // Write 15-bit format info around finders (ISO/IEC 18004 Figure 25 Copy A & Copy B)
    for (let i = 0; i < 15; i++) {
      const bit = ((fmt >> (14 - i)) & 1) === 1;
      const [r, c] = fmtCoordsA[i];
      g[r][c] = bit;
      if (i < 7) {
        g[n - 1 - i][8] = bit;
      } else {
        g[8][n - 15 + i] = bit;
      }
    }
    // Penalty score (row/col runs + dark balance)
    let score = 0;
    let dark = 0;
    for (let r = 0; r < n; r++) {
      let run = 1;
      for (let c = 0; c < n; c++) {
        if (g[r][c]) dark++;
        if (c > 0 && g[r][c] === g[r][c - 1]) {
          run++;
          if (run === 5) score += 3;
          else if (run > 5) score += 1;
        } else {
          run = 1;
        }
      }
    }
    for (let c = 0; c < n; c++) {
      let run = 1;
      for (let r = 1; r < n; r++) {
        if (g[r][c] === g[r - 1][c]) {
          run++;
          if (run === 5) score += 3;
          else if (run > 5) score += 1;
        } else {
          run = 1;
        }
      }
    }
    const pct = Math.abs((dark * 100) / (n * n) - 50);
    score += Math.floor(pct / 5) * 10;
    if (score < bestScore) {
      bestScore = score;
      bestGrid = g;
    }
  }

  return bestGrid;
}
