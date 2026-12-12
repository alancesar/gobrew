# /// script
# requires-python = ">=3.10,<3.15"
# dependencies = ["pymupdf~=2.2"]
# ///
"""Write the text of a PDF to a file, with a "<<<PAGE n>>>" marker per page.

cmd/stylegen reads its output. Run it with uv, which creates an isolated
environment with PyMuPDF from the metadata above:

    uv run tools/pdftext.py <input.pdf> <output.txt>
"""

import sys

import pymupdf

# Ligatures are decomposed, so "ﬁ" comes out as "fi".
FLAGS = pymupdf.TEXTFLAGS_TEXT & ~pymupdf.TEXT_PRESERVE_LIGATURES


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: pdftext.py <input.pdf> <output.txt>", file=sys.stderr)
        return 2
    with pymupdf.open(sys.argv[1]) as doc, open(sys.argv[2], "w", encoding="utf-8") as out:
        for number, page in enumerate(doc, start=1):
            out.write(f"\n<<<PAGE {number}>>>\n")
            out.write(page.get_text("text", flags=FLAGS))
    return 0


if __name__ == "__main__":
    sys.exit(main())
