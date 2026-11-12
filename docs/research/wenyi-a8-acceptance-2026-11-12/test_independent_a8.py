"""Independent acceptance counterexamples; source worktree is read-only."""

import hashlib
import importlib.util
from pathlib import Path
from types import SimpleNamespace

from bs4 import BeautifulSoup
from wenyi_core.agents.annotation_aligner import (
    AnnotationAlignment,
    AnnotationUnit,
    fallback_alignment,
    target_digest,
)

from indexvt_wenyi.project import alignment_state, bounded_alignment

ROOT = Path("E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0")
spec = importlib.util.spec_from_file_location(
    "acceptance_checks_under_review", ROOT / "integrations/wenyi/tools/epub_inline_checks.py"
)
checks = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checks)


def test_retry_preserves_already_aligned_annotation():
    unit = AnnotationUnit(
        unit_id="two-annotations",
        source="林舟登船，随后转身。",
        target="Lin Zhou boarded the boat, then turned around.",
        items=(
            {"id": "name", "mode": "range", "relation": "format",
             "source_start": 0, "source_end": 2, "source_text": "林舟"},
            {"id": "route", "mode": "range", "relation": "internal_link",
             "source_start": 7, "source_end": 9, "source_text": "转身"},
        ),
    )
    fallback = fallback_alignment(unit)
    correct = {
        "id": "name", "mode": "range", "status": "aligned", "method": "llm_markers",
        "target_start": 0, "target_end": len("Lin Zhou"),
    }
    partial = AnnotationAlignment(
        unit_id=unit.unit_id,
        target_digest=target_digest(unit.target),
        placements=(correct, fallback.placements[1]),
        used_fallback=True,
    )
    attempts = []

    def align(_unit):
        attempts.append(1)
        return partial

    state = alignment_state()
    result = bounded_alignment(align, SimpleNamespace(start_batch=lambda: None), unit, state)
    assert len(attempts) == 2
    assert result.placements[0] == correct, (
        "A valid name annotation must survive when the other annotation still falls back; "
        f"got {result.placements[0]!r}, stats={state!r}"
    )


def test_acceptance_rejects_same_label_at_wrong_occurrence():
    target = "Go east. Then Go east."
    metadata = {
        "epub_annotations": {
            "items": [{"id": "direction", "relation": "internal_link", "source_text": "向东"}],
            "placements": [{
                "id": "direction", "mode": "range", "status": "aligned", "method": "llm_markers",
                "target_start": 0, "target_end": len("Go east"),
            }],
            "target_digest": hashlib.sha256(target.encode()).hexdigest(),
        }
    }
    expectation = checks.frozen_expectation(
        SimpleNamespace(target=target, meta=metadata),
        "internal_link", "#p-two", "a", "chapter2.xhtml#ch-two",
    )
    wrong = BeautifulSoup(
        '<p id="p-two">Go east. Then <a href="chapter2.xhtml#ch-two">Go east</a>.</p>',
        "html.parser",
    )
    reason = checks.check_expectation(wrong, expectation)
    assert reason, "The link is on the second occurrence, while frozen placement specifies the first"
