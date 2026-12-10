"""Check self-consistency of illustrative report trees; this is not a schema or renderer test."""

from __future__ import annotations

import json
from pathlib import Path

ROOT = Path(__file__).parent
REGIONS = {"reportHeader", "pageHeader", "groupHeader", "detail", "groupFooter", "summary", "pageFooter", "reportFooter"}
TAGS = {"flex", "section", "grid", "slot", "list"}


def validate(path: Path) -> None:
    report = json.loads(path.read_text(encoding="utf-8"))
    assert report["type"] == "report" and report["mode"] == "report", path
    fields = report["fields"]
    aliases = {model["alias"] for model in report["models"]}
    assert len(aliases) == len(report["models"]), path
    bound_properties = {
        (field["binding"]["modelAlias"], field["binding"]["property"])
        for field in fields.values()
        if "binding" in field
    }
    for key, field in fields.items():
        if "binding" in field:
            assert field["binding"]["modelAlias"] in aliases, (path, key)
        if "aggregate" in field:
            assert field["aggregate"]["modelAlias"] in aliases, (path, key)
    seen_ids: set[str] = set()

    def visit(node: dict) -> None:
        assert node["tag"] in TAGS, (path, node)
        if "id" in node:
            assert node["id"] not in seen_ids, (path, node["id"])
            seen_ids.add(node["id"])
        if node["tag"] == "slot":
            assert node["field"] in fields, (path, node["field"])
        props = node.get("props", {})
        if "region" in props:
            assert props["region"] in REGIONS, (path, props["region"])
        if "reportCollection" in props:
            assert props["reportCollection"] in aliases, (path, props["reportCollection"])
        for group_key in props.get("reportGroupKeys", []):
            alias, property_name = group_key.split(":", 1)
            assert (alias, property_name) in bound_properties, (path, group_key)
        if node["tag"] == "list":
            source = props["dataSource"]
            assert source["name"] in {model["modelName"] for model in report["models"]}, path
            for column in props["columns"]:
                assert column["key"] in fields, (path, column["key"])
        for child in node.get("children", []):
            visit(child)

    visit(report["template"])


if __name__ == "__main__":
    samples = sorted(ROOT.glob("*.json"))
    for sample in samples:
        validate(sample)
        print(f"OK {sample.name}")
    print(f"Validated {len(samples)} illustrative report trees; runtime compatibility is not established.")
