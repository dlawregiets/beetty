#!/usr/bin/env python3
"""Keep CHANGELOG.md in shape for the release task.

`backfill` adds a Keep a Changelog section for every `v*` tag that has none,
from the commit subjects since the previous tag. `move-unreleased` turns the
`[Unreleased]` entries into the section for a new version. `check` is what the
release workflow runs before it builds.
"""

import argparse
import re
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

HEADING = re.compile(r"^## \[([^\]]+)\][^\n]*$", re.MULTILINE)
INTRO_NOTE = "Release sections that were not written by hand came from commit subjects."
SKIP_TYPES = {"docs", "test", "chore", "release"}
CATEGORY = {"feat": "Added", "fix": "Fixed"}
ORDER = ["Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"]


def git(*args: str) -> str:
    return subprocess.check_output(["git", *args], text=True).strip()


def version_key(tag: str) -> tuple[int, ...]:
    return tuple(int(part) for part in tag.lstrip("v").split("."))


def version_tags() -> list[str]:
    tags = [
        tag
        for tag in git("tag", "--list", "v[0-9]*").splitlines()
        if re.fullmatch(r"v\d+\.\d+\.\d+", tag)
    ]
    return sorted(tags, key=version_key)


def tag_date(tag: str) -> str:
    return git("log", "-1", "--format=%ad", "--date=short", tag)


def subjects_between(previous: str | None, tag: str) -> list[str]:
    described = f"{previous}..{tag}" if previous else tag
    out = git("log", "--format=%s", described)
    return out.splitlines() if out else []


def classify(subject: str) -> str | None:
    match = re.match(r"^([A-Za-z]+)(?:\([^)]*\))?!?:\s+", subject)
    if match is None:
        return "Changed" if not subject.startswith("Merge ") else None
    kind = match.group(1).lower()
    if kind in SKIP_TYPES:
        return None
    return CATEGORY.get(kind, "Changed")


def render_section(version: str, date: str, subjects: list[str]) -> str:
    buckets: dict[str, list[str]] = {}
    for subject in subjects:
        category = classify(subject)
        if category is not None:
            buckets.setdefault(category, []).append(subject)
    lines = [f"## [{version}] - {date}", ""]
    if not buckets:
        lines.append("- No user-visible changes.")
        return "\n".join(lines) + "\n"
    for category in ORDER:
        if category in buckets:
            lines.append(f"### {category}")
            lines.append("")
            lines.extend(f"- {subject}" for subject in buckets[category])
            lines.append("")
    return "\n".join(lines).rstrip() + "\n"


@dataclass
class Section:
    name: str
    start: int
    end: int


def parse_sections(text: str) -> list[Section]:
    headings = list(HEADING.finditer(text))
    sections = []
    for index, heading in enumerate(headings):
        end = headings[index + 1].start() if index + 1 < len(headings) else len(text)
        sections.append(Section(heading.group(1), heading.start(), end))
    return sections


def section_body(text: str, section: Section) -> str:
    start = text.find("\n", section.start)
    if start == -1:
        return ""
    return text[start + 1 : section.end]


def is_empty(body: str) -> bool:
    return all(not line.strip() for line in body.splitlines())


def find(sections: list[Section], name: str) -> Section | None:
    return next((section for section in sections if section.name.lower() == name), None)


def add_intro_note(text: str) -> str:
    if INTRO_NOTE in text:
        return text
    sections = parse_sections(text)
    at = sections[0].start if sections else len(text)
    return text[:at].rstrip() + "\n\n" + INTRO_NOTE + "\n\n" + text[at:]


def insert_section(text: str, version: str, block: str) -> str:
    """Put a section in place without changing the text of existing sections."""
    target = version_key(version)
    for section in parse_sections(text):
        if not re.fullmatch(r"\d+\.\d+\.\d+", section.name):
            continue
        if version_key(section.name) < target:
            return text[: section.start] + block + "\n" + text[section.start :]
    return text.rstrip() + "\n\n" + block + "\n"


def backfill(path: Path) -> bool:
    text = add_intro_note(path.read_text())
    present = {section.name for section in parse_sections(text)}
    tags = version_tags()
    missing = [tag for tag in tags if tag.lstrip("v") not in present]
    if not missing:
        path.write_text(text)
        return False

    previous: dict[str, str | None] = {}
    earlier = None
    for tag in tags:
        previous[tag] = earlier
        earlier = tag

    if find(parse_sections(text), "unreleased") is None:
        text = text.rstrip() + "\n\n## [Unreleased]\n"

    for tag in sorted(missing, key=version_key, reverse=True):
        version = tag.lstrip("v")
        block = render_section(
            version, tag_date(tag), subjects_between(previous[tag], tag)
        )
        text = insert_section(text, version, block)
    path.write_text(text)
    return True


def move_unreleased(path: Path, version: str, date: str) -> None:
    text = path.read_text()
    unreleased = find(parse_sections(text), "unreleased")
    if unreleased is None:
        sys.exit("ERROR: CHANGELOG.md has no '## [Unreleased]' section")
    content = section_body(text, unreleased).strip()
    if not content:
        content = "- No user-visible changes."
    replacement = f"## [Unreleased]\n\n## [{version}] - {date}\n\n{content}\n\n"
    path.write_text(text[: unreleased.start] + replacement + text[unreleased.end :])


def check(path: Path, version: str) -> None:
    text = path.read_text()
    sections = parse_sections(text)
    if not any(section.name == version for section in sections):
        sys.exit(f"ERROR: CHANGELOG.md has no '## [{version}]' section")
    unreleased = find(sections, "unreleased")
    if unreleased is None:
        sys.exit("ERROR: CHANGELOG.md has no '## [Unreleased]' section")
    if not is_empty(section_body(text, unreleased)):
        sys.exit("ERROR: CHANGELOG.md still has entries under '## [Unreleased]'")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    common = argparse.ArgumentParser(add_help=False)
    common.add_argument("--path", type=Path, default=Path("CHANGELOG.md"))
    commands = parser.add_subparsers(dest="command", required=True)

    commands.add_parser(
        "backfill", parents=[common], help="add missing sections for v* tags"
    )

    move = commands.add_parser(
        "move-unreleased", parents=[common], help="start a new version section"
    )
    move.add_argument("--version", required=True)
    move.add_argument("--date", required=True)

    verify = commands.add_parser(
        "check", parents=[common], help="verify a section and an empty Unreleased"
    )
    verify.add_argument("--version", required=True)

    args = parser.parse_args()
    if args.command == "backfill":
        backfill(args.path)
    elif args.command == "move-unreleased":
        move_unreleased(args.path, args.version, args.date)
    else:
        check(args.path, args.version)


if __name__ == "__main__":
    main()
