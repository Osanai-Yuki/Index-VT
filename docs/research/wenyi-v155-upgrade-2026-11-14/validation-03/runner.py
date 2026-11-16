"""One-command A8 verification; real-model runs require unoccupied GPU resources."""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import os
import subprocess
import sys
import time
from datetime import UTC, datetime
from importlib.metadata import version
from pathlib import Path


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def resource_state():
    flags = subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0
    gpu = subprocess.run(
        ["nvidia-smi", "--query-gpu=memory.total,memory.used,utilization.gpu,temperature.gpu", "--format=csv,noheader,nounits"],
        capture_output=True, text=True, creationflags=flags, check=False,
    )
    tasks = subprocess.run(["tasklist", "/FO", "CSV", "/NH"], capture_output=True,
                           text=True, creationflags=flags, check=False)
    owners = []
    for row in csv.reader(tasks.stdout.splitlines()):
        if row and row[0].lower() in {"eurotrucks2.exe", "index-vt.exe", "llama-server.exe"}:
            owners.append({"name": row[0], "pid": row[1]})
    result = {"owners": owners, "gpu_query_exit": gpu.returncode}
    if gpu.returncode == 0 and gpu.stdout.strip():
        total, used, utilization, temperature = [int(v.strip()) for v in gpu.stdout.splitlines()[0].split(",")]
        result.update(total_mib=total, used_mib=used, utilization_percent=utilization,
                      temperature_c=temperature)
    return result


def wait_for_resources():
    """Require two quiet samples; wait only for transient load, never user owners."""
    samples = []
    quiet = 0
    for attempt in range(8):
        state = resource_state()
        samples.append(dict(state))
        if state["owners"] or "total_mib" not in state:
            break
        if state["utilization_percent"] <= 20 and state["total_mib"] - state["used_mib"] >= 2300:
            quiet += 1
            if quiet == 2:
                return {**state, "ready": True, "samples": samples}
        else:
            quiet = 0
        if attempt < 7:
            time.sleep(2)
    return {**state, "ready": False, "samples": samples}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--resources", type=Path, required=True)
    parser.add_argument("--gold", type=Path, required=True)
    parser.add_argument("--output-root", type=Path, required=True)
    args = parser.parse_args()
    source, output = args.source_root.resolve(), args.output_root.resolve()
    if output.exists():
        parser.error("Choose a NEW output directory; previous evidence is preserved")
    output.mkdir(parents=True)
    (output / "gold.json").write_bytes(args.gold.read_bytes())
    (output / "runner.py").write_bytes(Path(__file__).read_bytes())
    scratch = Path(__file__).resolve().parents[1] / ".tmp-a8-auto-tests" / hashlib.sha256(str(output).encode()).hexdigest()[:16]
    scratch.mkdir(parents=True)
    record = {"date_utc": datetime.now(UTC).isoformat(), "source_root": str(source),
              "source_commit": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=source, text=True).strip(),
              "gold_sha256": digest(args.gold), "runner_sha256": digest(Path(__file__)),
              "commands": [], "gold_runs": [],
              "end_to_end": [], "reader_manual": "not_run", "task8_complete": False}
    record["runtime_versions"] = {name: version(name) for name in ("indexvt-wenyi-p0", "wenyi-core", "wenyi-cli")}
    record["source_diff_sha256"] = hashlib.sha256(subprocess.check_output(["git", "diff", "--binary", "HEAD"], cwd=source)).hexdigest()
    record["upstream_lock"] = json.loads((source / "integrations/wenyi/upstream.lock.json").read_text(encoding="utf-8"))
    env = dict(os.environ, PYTHONDONTWRITEBYTECODE="1", NO_COLOR="1",
               TIKTOKEN_CACHE_DIR=str(source / ".tmp-wenyi-p0/tiktoken"))
    protected = [source / p for p in (
        "app/go.mod", "app/go.sum", "app/build/bin/Index-VT.exe",
        "docs/review-2026-10-17/idle-warning-dark.png",
        "docs/review-2026-10-17/idle-warning-light.png",
        "docs/review-2026-10-17/workflow-results.json",
    )]
    before = {str(p): digest(p) for p in protected}

    def command(label, arguments):
        flags = subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0
        done = subprocess.run(arguments, cwd=source, env=env, stdout=subprocess.PIPE,
                              stderr=subprocess.STDOUT, creationflags=flags, check=False)
        (output / f"{label}.log").write_bytes(done.stdout)
        record["commands"].append({"label": label, "arguments": list(map(str, arguments)),
                                   "exit_code": done.returncode})
        return done.returncode == 0

    exit_code = 1
    try:
        pytest_ok = command("pytest", [sys.executable, "-X", "utf8", "-m", "pytest", "-q", "-p", "no:cacheprovider",
                                       "--basetemp=" + str(scratch / "pytest"), "integrations/wenyi/tests"])
        ruff_ok = command("ruff", [sys.executable, "-m", "ruff", "check", "--no-cache", "integrations/wenyi/src",
                                   "integrations/wenyi/tools", "integrations/wenyi/tests"])
        if not (pytest_ok and ruff_ok):
            record["status"] = "offline_failed"
            return 1
        state = wait_for_resources()
        record["resources_before"] = state
        if not state["ready"]:
            record["status"] = "resource_blocked"
            record["real_model"] = "not_run"
            exit_code = 2
            return exit_code

        # Gold source/target spans are authored independently of model responses.
        sys.path.insert(0, str(source / "integrations/wenyi/tools"))
        from diagnose_alignment import probe_item
        from indexvt_wenyi.engine import Engine
        from indexvt_wenyi.identity import ModelIdentity
        from wenyi_core.agents.annotation_aligner import AnnotationUnit

        corpus = json.loads(args.gold.read_text(encoding="utf-8"))
        identity = ModelIdentity.capture(args.resources / "models/Index-Translate-2B.Q4_K_M.gguf")
        if identity.sha256 != corpus["model_sha256"]:
            raise RuntimeError("Model SHA-256 differs from the frozen gold corpus")
        record["model"] = identity.to_dict()
        record["gold_cases"] = len(corpus["cases"])
        for repeat in range(2):
            state = wait_for_resources()
            if not state["ready"]:
                record["status"] = "resource_blocked"
                record["resources_blocking"] = state
                exit_code = 2
                return exit_code
            with Engine(args.resources / "thirdparty/llama-server/llama-server.exe", identity,
                        output / f"gold-engine-{repeat + 1}") as engine:
                for case in corpus["cases"]:
                    unit = AnnotationUnit(case["id"], case["source"], case["target"], (case["item"],))
                    result = probe_item(engine.base, unit, case["item"], identity)
                    actual = result.get("placements", [])
                    result["gold_match"] = bool(len(actual) == 1 and result["outcome"] == "aligned"
                                                and [actual[0]["target_start"], actual[0]["target_end"]] == case["expected_range"])
                    result["repeat"] = repeat + 1
                    record["gold_runs"].append(result)
            if not all(r["gold_match"] for r in record["gold_runs"]):
                record["status"] = "gold_failed"
                return 1
        # Only proceed to fresh-book runs once frozen semantic probes pass.
        for repeat in range(2):
            state = wait_for_resources()
            if not state["ready"]:
                record["status"] = "resource_blocked"
                record["resources_blocking"] = state
                return 2
            ok = command(f"epub-{repeat + 1}", [sys.executable, "-X", "utf8",
                         str(source / "integrations/wenyi/tools/verify_epub_inline.py"),
                         "--resources", str(args.resources), "--root", str(source),
                         "--output", str(output / f"epub-{repeat + 1}.json")])
            record["end_to_end"].append({"repeat": repeat + 1, "passed": ok})
            if not ok:
                record["status"] = "end_to_end_failed"
                return 1
        record["status"] = "engineering_pass_reader_pending"
        exit_code = 0
        return exit_code
    except Exception as error:  # noqa: BLE001 - persist failed verification as evidence
        record["status"] = "execution_error"
        record["error"] = repr(error)
        return 1
    finally:
        record["protected_unchanged"] = all(p.is_file() and digest(p) == before[str(p)] for p in protected)
        record["protection"] = before
        if not record["protected_unchanged"]:
            record["status"] = "protection_failed"
        (output / "results.json").write_text(json.dumps(record, ensure_ascii=False, indent=2), encoding="utf-8")
        print(json.dumps({"status": record.get("status"), "protected_unchanged": record["protected_unchanged"],
                          "results": str(output / "results.json"), "task8_complete": False}, ensure_ascii=False))
        if not record["protected_unchanged"]:
            raise RuntimeError("Protected files changed; validation cannot pass")


if __name__ == "__main__":
    raise SystemExit(main())
