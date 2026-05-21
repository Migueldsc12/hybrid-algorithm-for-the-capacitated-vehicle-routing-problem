#!/usr/bin/env python3
"""
Generate comparison charts from comparisons_report.txt (our solutions vs optimal).
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

import matplotlib.pyplot as plt
import numpy as np
import pandas as pd

# ---------------------------------------------------------------------------
# Constants
# ---------------------------------------------------------------------------

FOLDERS = ["AGS", "DIMACS", "Golden", "X"]
FOLDER_COLORS = {
    "AGS": "#e74c3c",
    "DIMACS": "#3498db",
    "Golden": "#2ecc71",
    "X": "#9b59b6",
}
STAGES = ["Population", "Scatter", "Golden", "Prolog", "3Opt"]
STAGE_LABELS = {
    "Population": "Población",
    "Scatter": "Scatter",
    "Golden": "Golden",
    "Prolog": "Prolog",
    "3Opt": "3-opt",
}
GAP_OUTLIER_THRESHOLD = 50.0  # filter broken solutions (e.g. X-n876-k59)

# ---------------------------------------------------------------------------
# Parser
# ---------------------------------------------------------------------------

def _parse_float(value: str) -> float:
    return float(value.replace(",", ""))


def parse_report(path: str | Path) -> list[dict]:
    """Parse comparisons_report.txt into a list of per-instance dicts."""
    text = Path(path).read_text(encoding="utf-8")
    blocks = re.split(r"-{10,}\s*\n", text)

    current_folder: str | None = None
    records: list[dict] = []

    folder_re = re.compile(r"^Carpeta:\s*(\S+)\s*$", re.MULTILINE)
    instance_re = re.compile(r"--- Comparando Instancia:\s*(.+?)\s*---")

    patterns = {
        "opt_cost": re.compile(r"Costo Óptimo:\s*([\d,\.]+)"),
        "our_cost": re.compile(r"Costo Actual:\s*([\d,\.]+)"),
        "gap": re.compile(r"Gap \(Desvío\):\s*([\d\.]+)%"),
        "nodes": re.compile(r"Nodos:\s*(\d+)"),
        "time_pop": re.compile(r"Tiempo Población:\s*([\d\.]+)s"),
        "time_scatter": re.compile(r"Tiempo Scatter:\s*([\d\.]+)s"),
        "time_golden": re.compile(r"Tiempo Golden:\s*([\d\.]+)s"),
        "time_prolog": re.compile(r"Tiempo Prolog:\s*([\d\.]+)s"),
        "time_3opt": re.compile(r"Tiempo 3-opt:\s*([\d\.]+)s"),
        "cost_pop": re.compile(r"Resultado Población:\s*([\d,\.]+)"),
        "cost_scatter": re.compile(r"Resultado Scatter:\s*([\d,\.]+)"),
        "cost_golden": re.compile(r"Resultado Golden:\s*([\d,\.]+)"),
        "cost_prolog": re.compile(r"Resultado Prolog:\s*([\d,\.]+)"),
        "cost_3opt": re.compile(r"Resultado 3-opt:\s*([\d,\.]+)"),
        "imp_pop_scatter": re.compile(r"Mejora Población→Scatter:\s*([\d\.]+)%"),
        "imp_scatter_golden": re.compile(r"Mejora Scatter→Golden:\s*([\d\.]+)%"),
        "imp_golden_prolog": re.compile(r"Mejora Golden→Prolog:\s*([\d\.]+)%"),
        "imp_prolog_3opt": re.compile(r"Mejora Prolog→3-opt:\s*([\d\.]+)%"),
        "imp_total": re.compile(r"Mejora Total \(Población→3-opt\):\s*([\d\.]+)%"),
    }

    for block in blocks:
        fm = folder_re.search(block)
        if fm:
            current_folder = fm.group(1)

        im = instance_re.search(block)
        if not im or current_folder is None:
            continue

        def m(pat: re.Pattern[str]) -> float | None:
            match = pat.search(block)
            if not match:
                return None
            return _parse_float(match.group(1))

        gap = m(patterns["gap"])
        nodes = m(patterns["nodes"])

        if gap is None:
            continue
        if gap > GAP_OUTLIER_THRESHOLD or nodes is None:
            continue

        records.append(
            {
                "folder": current_folder,
                "instance": im.group(1).strip(),
                "opt_cost": m(patterns["opt_cost"]),
                "our_cost": m(patterns["our_cost"]),
                "gap": gap,
                "nodes": int(nodes),
                "time_population": m(patterns["time_pop"]),
                "time_scatter": m(patterns["time_scatter"]),
                "time_golden": m(patterns["time_golden"]),
                "time_prolog": m(patterns["time_prolog"]),
                "time_3opt": m(patterns["time_3opt"]),
                "cost_population": m(patterns["cost_pop"]),
                "cost_scatter": m(patterns["cost_scatter"]),
                "cost_golden": m(patterns["cost_golden"]),
                "cost_prolog": m(patterns["cost_prolog"]),
                "cost_3opt": m(patterns["cost_3opt"]),
                "imp_pop_scatter": m(patterns["imp_pop_scatter"]),
                "imp_scatter_golden": m(patterns["imp_scatter_golden"]),
                "imp_golden_prolog": m(patterns["imp_golden_prolog"]),
                "imp_prolog_3opt": m(patterns["imp_prolog_3opt"]),
                "imp_total": m(patterns["imp_total"]),
            }
        )

    return records


def to_dataframe(records: list[dict]) -> pd.DataFrame:
    df = pd.DataFrame(records)
    df["folder"] = pd.Categorical(df["folder"], categories=FOLDERS, ordered=True)
    return df.sort_values(["folder", "nodes", "instance"]).reset_index(drop=True)


# ---------------------------------------------------------------------------
# Plot helpers
# ---------------------------------------------------------------------------

def _save(fig: plt.Figure, output_dir: Path, name: str) -> None:
    output_dir.mkdir(parents=True, exist_ok=True)
    path = output_dir / name
    fig.savefig(path, dpi=150, bbox_inches="tight")
    plt.close(fig)
    print(f"  Saved {path}")


def _folder_subset(df: pd.DataFrame, folder: str) -> pd.DataFrame:
    return df[df["folder"] == folder]


# ---------------------------------------------------------------------------
# Chart 1: Gap per instance (subplot per folder)
# ---------------------------------------------------------------------------

def plot_gap_per_instance(df: pd.DataFrame, output_dir: Path) -> None:
    fig, axes = plt.subplots(2, 2, figsize=(22, 12))
    axes = axes.flatten()

    for ax, folder in zip(axes, FOLDERS):
        sub = _folder_subset(df, folder).sort_values("instance")
        if sub.empty:
            ax.set_visible(False)
            continue

        names = sub["instance"].tolist()
        x = np.arange(len(sub))
        colors = [FOLDER_COLORS[folder]] * len(sub)
        ax.bar(x, sub["gap"], color=colors, alpha=0.85, width=0.8)
        ax.axhline(5, color="#f39c12", linestyle="--", linewidth=1, label="5%")
        ax.axhline(10, color="#e74c3c", linestyle="--", linewidth=1, label="10%")
        ax.set_title(f"{folder} ({len(sub)} instancias)")
        ax.set_ylabel("Gap (%)")
        ax.set_xlabel("Instancia")
        ax.set_xticks(x)
        label_fs = 5 if len(sub) > 50 else 7
        ax.set_xticklabels(names, rotation=90, ha="center", fontsize=label_fs)
        ax.legend(loc="upper right", fontsize=8)
        ax.grid(axis="y", alpha=0.3)

    fig.suptitle("Gap vs óptimo por instancia", fontsize=14, fontweight="bold")
    fig.tight_layout()
    _save(fig, output_dir, "01_gap_per_instance.png")


# ---------------------------------------------------------------------------
# Chart 2: Average gap per folder
# ---------------------------------------------------------------------------

def plot_avg_gap_per_folder(df: pd.DataFrame, output_dir: Path) -> None:
    stats = df.groupby("folder", observed=True)["gap"].agg(["mean", "std", "count"])
    stats = stats.reindex(FOLDERS).dropna(subset=["mean"])

    fig, ax = plt.subplots(figsize=(8, 5))
    x = np.arange(len(stats))
    colors = [FOLDER_COLORS[f] for f in stats.index]
    bars = ax.bar(
        x,
        stats["mean"],
        yerr=stats["std"],
        capsize=6,
        color=colors,
        alpha=0.9,
        edgecolor="white",
    )
    ax.axhline(5, color="#f39c12", linestyle="--", linewidth=1.2, label="5%")
    ax.axhline(10, color="#e74c3c", linestyle="--", linewidth=1.2, label="10%")
    ax.set_xticks(x)
    ax.set_xticklabels([f"{f}\n(n={int(stats.loc[f, 'count'])})" for f in stats.index])
    ax.set_ylabel("Gap promedio (%)")
    ax.set_title("Gap promedio por familia de benchmarks")
    ax.legend()
    ax.grid(axis="y", alpha=0.3)

    for bar, mean_val in zip(bars, stats["mean"]):
        ax.text(
            bar.get_x() + bar.get_width() / 2,
            bar.get_height() + 0.15,
            f"{mean_val:.2f}%",
            ha="center",
            va="bottom",
            fontsize=10,
        )

    global_gap = df["gap"].mean()
    ax.axhline(global_gap, color="#7f8c8d", linestyle=":", linewidth=1.2,
               label=f"Global ({global_gap:.2f}%)")
    ax.legend()
    fig.tight_layout()
    _save(fig, output_dir, "02_avg_gap_per_folder.png")


# ---------------------------------------------------------------------------
# Chart 3: Box plot gap distribution
# ---------------------------------------------------------------------------

def plot_gap_boxplot(df: pd.DataFrame, output_dir: Path) -> None:
    fig, ax = plt.subplots(figsize=(9, 5))
    data = [_folder_subset(df, f)["gap"].values for f in FOLDERS]
    data = [d for d in data if len(d) > 0]
    labels = [f for f in FOLDERS if len(_folder_subset(df, f)) > 0]

    bp = ax.boxplot(
        data,
        tick_labels=labels,
        patch_artist=True,
        medianprops={"color": "black", "linewidth": 2},
    )
    for patch, folder in zip(bp["boxes"], labels):
        patch.set_facecolor(FOLDER_COLORS[folder])
        patch.set_alpha(0.7)

    ax.axhline(5, color="#f39c12", linestyle="--", linewidth=1)
    ax.axhline(10, color="#e74c3c", linestyle="--", linewidth=1)
    ax.set_ylabel("Gap (%)")
    ax.set_title("Distribución del gap por familia")
    ax.grid(axis="y", alpha=0.3)
    fig.tight_layout()
    _save(fig, output_dir, "03_gap_boxplot.png")


# ---------------------------------------------------------------------------
# Chart 4: Scatter gap vs nodes
# ---------------------------------------------------------------------------

def plot_gap_vs_nodes(df: pd.DataFrame, output_dir: Path) -> None:
    fig, ax = plt.subplots(figsize=(10, 6))
    for folder in FOLDERS:
        sub = _folder_subset(df, folder)
        if sub.empty:
            continue
        ax.scatter(
            sub["nodes"],
            sub["gap"],
            c=FOLDER_COLORS[folder],
            label=folder,
            alpha=0.75,
            s=40,
            edgecolors="white",
            linewidths=0.5,
        )

    ax.axhline(5, color="#f39c12", linestyle="--", linewidth=1, alpha=0.8)
    ax.axhline(10, color="#e74c3c", linestyle="--", linewidth=1, alpha=0.8)
    ax.set_xscale("log")
    ax.set_xlabel("Nodos (escala log)")
    ax.set_ylabel("Gap (%)")
    ax.set_title("Gap vs tamaño de instancia")
    ax.legend()
    ax.grid(alpha=0.3)
    fig.tight_layout()
    _save(fig, output_dir, "04_gap_vs_nodes.png")


# ---------------------------------------------------------------------------
# Chart 5: Stage cost evolution (normalized to Population = 100%)
# ---------------------------------------------------------------------------

def plot_stage_cost_evolution(df: pd.DataFrame, output_dir: Path) -> None:
    cost_cols = [
        "cost_population",
        "cost_scatter",
        "cost_golden",
        "cost_prolog",
        "cost_3opt",
    ]

    fig, ax = plt.subplots(figsize=(9, 5))
    x = np.arange(len(STAGES))

    for folder in FOLDERS:
        sub = _folder_subset(df, folder)
        if sub.empty:
            continue

        norms = []
        for _, row in sub.iterrows():
            base = row["cost_population"]
            if base is None or base <= 0:
                continue
            stage_vals = [row[c] for c in cost_cols]
            if any(v is None for v in stage_vals):
                continue
            norms.append([100.0 * v / base for v in stage_vals])

        if not norms:
            continue

        avg = np.mean(norms, axis=0)
        ax.plot(
            x,
            avg,
            marker="o",
            linewidth=2,
            label=folder,
            color=FOLDER_COLORS[folder],
        )

    ax.set_xticks(x)
    ax.set_xticklabels([STAGE_LABELS[s] for s in STAGES])
    ax.set_ylabel("Costo normalizado (% de Población)")
    ax.set_title("Evolución del costo por etapa (promedio por familia)")
    ax.axhline(100, color="#bdc3c7", linestyle=":", linewidth=1)
    ax.legend()
    ax.grid(alpha=0.3)
    ax.invert_yaxis()
    fig.tight_layout()
    _save(fig, output_dir, "05_stage_cost_evolution.png")


# ---------------------------------------------------------------------------
# Chart 6: Stacked bar — average time per stage per folder
# ---------------------------------------------------------------------------

def plot_time_per_stage(df: pd.DataFrame, output_dir: Path) -> None:
    time_cols = [
        "time_population",
        "time_scatter",
        "time_golden",
        "time_prolog",
        "time_3opt",
    ]
    stage_colors = ["#1abc9c", "#3498db", "#e67e22", "#9b59b6", "#34495e"]

    fig, ax = plt.subplots(figsize=(10, 5))
    folders_present = [f for f in FOLDERS if len(_folder_subset(df, f)) > 0]
    y = np.arange(len(folders_present))
    left = np.zeros(len(folders_present))

    for col, stage, color in zip(time_cols, STAGES, stage_colors):
        means = []
        for folder in folders_present:
            sub = _folder_subset(df, folder)
            vals = sub[col].dropna()
            means.append(vals.mean() if len(vals) else 0.0)
        means = np.array(means)
        ax.barh(
            y,
            means,
            left=left,
            height=0.6,
            label=STAGE_LABELS[stage],
            color=color,
            alpha=0.9,
        )
        left += means

    ax.set_yticks(y)
    ax.set_yticklabels(folders_present)
    ax.set_xscale("log")
    ax.set_xlabel("Tiempo promedio (s, escala log)")
    ax.set_title("Tiempo promedio por etapa y familia")
    ax.legend(loc="lower right", fontsize=8)
    ax.grid(axis="x", alpha=0.3)
    fig.tight_layout()
    _save(fig, output_dir, "06_time_per_stage.png")


# ---------------------------------------------------------------------------
# Chart 7: Spider / radar — multi-metric per folder
# ---------------------------------------------------------------------------

def plot_spider_chart(df: pd.DataFrame, output_dir: Path) -> None:
    """
    Metrics (higher on radar = better for solver, except gap inverted):
    - gap_score: 100 - avg_gap (higher is better)
    - imp_total, imp_pop_scatter, imp_scatter_golden
    - time_efficiency: improvement per second of total runtime
    """
    metrics: list[tuple[str, str]] = []

    for folder in FOLDERS:
        sub = _folder_subset(df, folder)
        if sub.empty:
            continue

        avg_gap = sub["gap"].mean()
        avg_imp_total = sub["imp_total"].mean()
        avg_imp_ps = sub["imp_pop_scatter"].mean()
        avg_imp_sg = sub["imp_scatter_golden"].mean()

        time_cols = [
            "time_population",
            "time_scatter",
            "time_golden",
            "time_prolog",
            "time_3opt",
        ]
        total_times = sub[time_cols].sum(axis=1, min_count=1)
        imp_total = sub["imp_total"]
        valid = total_times.notna() & imp_total.notna() & (total_times > 0)
        if valid.any():
            time_eff = (imp_total[valid] / total_times[valid]).mean()
        else:
            time_eff = 0.0

        metrics.append(
            (
                folder,
                {
                    "gap_score": max(0.0, 100.0 - avg_gap),
                    "imp_total": avg_imp_total or 0.0,
                    "imp_pop_scatter": avg_imp_ps or 0.0,
                    "imp_scatter_golden": avg_imp_sg or 0.0,
                    "time_efficiency": time_eff * 1000.0,  # scale for visibility
                },
            )
        )

    if not metrics:
        return

    labels = [
        "Calidad\n(100−gap)",
        "Mejora\ntotal %",
        "Mejora\nPob→Scat %",
        "Mejora\nScat→Gold %",
        "Eficiencia\ntiempo",
    ]
    keys = ["gap_score", "imp_total", "imp_pop_scatter", "imp_scatter_golden", "time_efficiency"]
    n = len(labels)
    angles = np.linspace(0, 2 * np.pi, n, endpoint=False).tolist()
    angles += angles[:1]

    # Normalize each axis to 0-100 across folders for fair radar shape
    all_vals = {k: [m[1][k] for m in metrics] for k in keys}
    max_vals = {k: max(v) if max(v) > 0 else 1.0 for k, v in all_vals.items()}

    fig, ax = plt.subplots(figsize=(8, 8), subplot_kw=dict(polar=True))

    for folder, vals in metrics:
        normalized = [100.0 * vals[k] / max_vals[k] for k in keys]
        normalized += normalized[:1]
        ax.plot(angles, normalized, "o-", linewidth=2, label=folder, color=FOLDER_COLORS[folder])
        ax.fill(angles, normalized, alpha=0.15, color=FOLDER_COLORS[folder])

    ax.set_xticks(angles[:-1])
    ax.set_xticklabels(labels, fontsize=9)
    ax.set_ylim(0, 100)
    ax.set_title("Comparación multi-métrica por familia\n(valores normalizados 0–100)", pad=20)
    ax.legend(loc="upper right", bbox_to_anchor=(1.25, 1.1))
    fig.tight_layout()
    _save(fig, output_dir, "07_spider_chart.png")


# ---------------------------------------------------------------------------
# Chart 8: Heatmap — gap and total improvement
# ---------------------------------------------------------------------------

def plot_gap_heatmap(df: pd.DataFrame, output_dir: Path) -> None:
    sorted_df = df.sort_values("nodes").reset_index(drop=True)
    instance_labels = sorted_df["instance"].tolist()
    matrix = sorted_df[["gap", "imp_total"]].values
    col_labels = ["Gap (%)", "Mejora total (%)"]

    fig_height = max(8, len(sorted_df) * 0.12)
    fig, ax = plt.subplots(figsize=(6, fig_height))

    im = ax.imshow(matrix, aspect="auto", cmap="RdYlGn_r", vmin=0, vmax=15)
    ax.set_xticks([0, 1])
    ax.set_xticklabels(col_labels)
    ax.set_yticks(np.arange(len(instance_labels)))
    ax.set_yticklabels(instance_labels, fontsize=5)
    ax.set_title("Gap y mejora total por instancia (ordenado por nodos)")

    # Folder color strip on the left via ytick colors
    for i, folder in enumerate(sorted_df["folder"]):
        ax.get_yticklabels()[i].set_color(FOLDER_COLORS.get(str(folder), "black"))

    cbar = fig.colorbar(im, ax=ax, shrink=0.6)
    cbar.set_label("Valor (%)")
    fig.tight_layout()
    _save(fig, output_dir, "08_gap_heatmap.png")


# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------

def generate_all_plots(df: pd.DataFrame, output_dir: Path) -> None:
    print(f"Generating plots for {len(df)} instances → {output_dir}/")
    plot_gap_per_instance(df, output_dir)
    plot_avg_gap_per_folder(df, output_dir)
    plot_gap_boxplot(df, output_dir)
    plot_gap_vs_nodes(df, output_dir)
    plot_stage_cost_evolution(df, output_dir)
    plot_time_per_stage(df, output_dir)
    plot_spider_chart(df, output_dir)
    plot_gap_heatmap(df, output_dir)
    print("Done.")


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Generate CVRP comparison plots from comparisons_report.txt"
    )
    parser.add_argument(
        "--report",
        default="comparisons_report.txt",
        help="Path to comparisons report (default: comparisons_report.txt)",
    )
    parser.add_argument(
        "--output",
        default="plots",
        help="Output directory for PNG files (default: plots)",
    )
    args = parser.parse_args()

    report_path = Path(args.report)
    if not report_path.is_file():
        raise SystemExit(f"Report not found: {report_path}")

    records = parse_report(report_path)
    if not records:
        raise SystemExit("No instances parsed from report.")

    df = to_dataframe(records)
    print(f"Parsed {len(df)} instances (filtered gap > {GAP_OUTLIER_THRESHOLD}%)")
    print(df.groupby("folder", observed=True).size().to_string())

    generate_all_plots(df, Path(args.output))


if __name__ == "__main__":
    main()
