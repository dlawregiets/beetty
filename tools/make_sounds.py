#!/usr/bin/env python3
"""Generate Beetty's message tones as small mono WAV files.

The tones are synthesized so they stay small, license-free, and reproducible:

    python3 tools/make_sounds.py

Outputs flutter_app/assets/sounds/{chime,bell,ping,blip}.wav. Requires only the
standard library.
"""

from __future__ import annotations

import array
import math
import struct
import wave
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
OUT_DIR = ROOT / "flutter_app/assets/sounds"
SAMPLE_RATE = 22050
PEAK = 0.55  # leave headroom so the tones never clip


def add_note(
    buffer: array.array,
    frequency: float,
    *,
    start: float,
    duration: float,
    decay: float,
    weight: float,
    harmonic: float = 0.3,
) -> None:
    """Mix one decaying sine note (plus one harmonic) into [buffer]."""
    first = int(start * SAMPLE_RATE)
    count = min(int(duration * SAMPLE_RATE), len(buffer) - first)
    for offset in range(count):
        t = offset / SAMPLE_RATE
        attack = min(1.0, t / 0.004) if t > 0 else 0.0
        value = math.sin(2 * math.pi * frequency * t)
        value += harmonic * math.sin(2 * math.pi * frequency * 2 * t)
        buffer[first + offset] += weight * value * attack * math.exp(-decay * t)


def finish(buffer: array.array) -> array.array:
    """Normalize to PEAK and convert to 16-bit samples."""
    peak = max((abs(value) for value in buffer), default=0.0) or 1.0
    scale = PEAK / peak
    samples = array.array("h")
    for value in buffer:
        samples.append(int(32767 * scale * value))
    return samples


def blank(seconds: float) -> array.array:
    return array.array("d", [0.0] * int(SAMPLE_RATE * seconds))


def chime() -> array.array:
    # Two notes a major third apart, the second entering slightly late.
    buffer = blank(0.6)
    add_note(buffer, 1046.5, start=0.0, duration=0.3, decay=7.0, weight=0.6)
    add_note(buffer, 1318.5, start=0.11, duration=0.49, decay=4.5, weight=0.55)
    return finish(buffer)


def bell() -> array.array:
    # Softer, lower strike with a long tail.
    buffer = blank(0.8)
    add_note(buffer, 440.0, start=0.0, duration=0.8, decay=3.4, weight=0.65)
    add_note(buffer, 440.44, start=0.0, duration=0.8, decay=3.8, weight=0.2)
    return finish(buffer)


def ping() -> array.array:
    buffer = blank(0.18)
    add_note(buffer, 1568.0, start=0.0, duration=0.18, decay=9.0, weight=0.9)
    return finish(buffer)


def blip() -> array.array:
    buffer = blank(0.1)
    add_note(
        buffer, 660.0, start=0.0, duration=0.1, decay=12.0, weight=0.8, harmonic=0.4
    )
    return finish(buffer)


def write_wav(name: str, samples: array.array) -> None:
    target = OUT_DIR / f"{name}.wav"
    with wave.open(str(target), "wb") as handle:
        handle.setnchannels(1)
        handle.setsampwidth(2)
        handle.setframerate(SAMPLE_RATE)
        handle.writeframes(struct.pack(f"<{len(samples)}h", *samples))
    print(f"{target.relative_to(ROOT)}  {target.stat().st_size} bytes")


def main() -> None:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    write_wav("chime", chime())
    write_wav("bell", bell())
    write_wav("ping", ping())
    write_wav("blip", blip())


if __name__ == "__main__":
    main()
