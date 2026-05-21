#!/usr/bin/env python3
"""
Genera un reporte LaTeX con tablas comparativas a partir de comparisons_report.txt.
"""

from __future__ import annotations

import argparse
import re
from dataclasses import dataclass, field
from pathlib import Path


@dataclass
class InstanceResult:
    name: str
    optimal_cost: float
    current_cost: float
    gap: float
    nodes: int | None = None
    time_population: float | None = None
    time_scatter: float | None = None
    time_golden: float | None = None
    time_three_opt: float | None = None
    time_prolog: float | None = None
    stage_population_cost: float | None = None
    stage_scatter_cost: float | None = None
    stage_golden_cost: float | None = None
    stage_three_opt_cost: float | None = None
    stage_prolog_cost: float | None = None


@dataclass
class FolderResult:
    name: str
    instances: list[InstanceResult] = field(default_factory=list)
    reported_avg_gap: float | None = None
    reported_count: int | None = None


@dataclass
class GlobalSummary:
    total_comparisons: int | None = None
    average_gap: float | None = None


def parse_number(raw: str) -> float:
    """Convierte un numero con separadores de miles (coma) a float."""
    return float(raw.replace(",", "").strip())


def escape_latex(text: str) -> str:
    """Escapa caracteres especiales para LaTeX."""
    replacements = {
        "\\": r"\textbackslash{}",
        "&": r"\&",
        "%": r"\%",
        "$": r"\$",
        "#": r"\#",
        "_": r"\_",
        "{": r"\{",
        "}": r"\}",
        "~": r"\textasciitilde{}",
        "^": r"\textasciicircum{}",
    }
    escaped = text
    for src, dst in replacements.items():
        escaped = escaped.replace(src, dst)
    return escaped


def parse_report(report_path: Path) -> tuple[list[FolderResult], GlobalSummary]:
    folder_re = re.compile(r"^Carpeta:\s*(.+?)\s*$")
    instance_re = re.compile(r"^--- Comparando Instancia:\s*(.+?)\s*---$")
    optimal_re = re.compile(r"^Costo Óptimo:\s*([0-9,]+(?:\.[0-9]+)?)\s*$")
    current_re = re.compile(r"^Costo Actual:\s*([0-9,]+(?:\.[0-9]+)?)\s*$")
    gap_re = re.compile(r"^Gap \(Desvío\):\s*(-?[0-9]+(?:\.[0-9]+)?)%\s*$")
    nodes_re = re.compile(r"^Nodos:\s*(\d+|N/D)\s*$")
    time_population_re = re.compile(r"^Tiempo Población:\s*([0-9]+(?:\.[0-9]+)?s|N/D)\s*$")
    time_scatter_re = re.compile(r"^Tiempo Scatter:\s*([0-9]+(?:\.[0-9]+)?s|N/D)\s*$")
    time_golden_re = re.compile(r"^Tiempo Golden:\s*([0-9]+(?:\.[0-9]+)?s|N/D)\s*$")
    time_three_opt_re = re.compile(r"^Tiempo 3-opt:\s*([0-9]+(?:\.[0-9]+)?s|N/D)\s*$")
    time_prolog_re = re.compile(r"^Tiempo Prolog:\s*([0-9]+(?:\.[0-9]+)?s|N/D)\s*$")
    stage_population_re = re.compile(r"^Resultado Población:\s*([0-9,]+(?:\.[0-9]+)?|N/D)\s*$")
    stage_scatter_re = re.compile(r"^Resultado Scatter:\s*([0-9,]+(?:\.[0-9]+)?|N/D)\s*$")
    stage_golden_re = re.compile(r"^Resultado Golden:\s*([0-9,]+(?:\.[0-9]+)?|N/D)\s*$")
    stage_three_opt_re = re.compile(r"^Resultado 3-opt:\s*([0-9,]+(?:\.[0-9]+)?|N/D)\s*$")
    stage_prolog_re = re.compile(r"^Resultado Prolog:\s*([0-9,]+(?:\.[0-9]+)?|N/D)\s*$")
    folder_summary_re = re.compile(
        r"^>> Resumen Carpeta\s+(.+?):\s+(\d+)\s+instancias\s+\|\s+Gap Promedio\s+=\s+(-?[0-9]+(?:\.[0-9]+)?)%\s*$"
    )
    global_total_re = re.compile(r"^Total de comparaciones realizadas:\s*(\d+)\s*$")
    global_gap_re = re.compile(r"^Gap Promedio Global:\s*(-?[0-9]+(?:\.[0-9]+)?)%\s*$")

    folders: list[FolderResult] = []
    global_summary = GlobalSummary()

    current_folder: FolderResult | None = None
    current_instance_name: str | None = None
    current_optimal: float | None = None
    current_current: float | None = None
    current_gap: float | None = None
    current_nodes: int | None = None
    current_time_population: float | None = None
    current_time_scatter: float | None = None
    current_time_golden: float | None = None
    current_time_three_opt: float | None = None
    current_time_prolog: float | None = None
    current_stage_population_cost: float | None = None
    current_stage_scatter_cost: float | None = None
    current_stage_golden_cost: float | None = None
    current_stage_three_opt_cost: float | None = None
    current_stage_prolog_cost: float | None = None

    def flush_current_instance() -> None:
        nonlocal current_instance_name
        nonlocal current_optimal
        nonlocal current_current
        nonlocal current_gap
        nonlocal current_nodes
        nonlocal current_time_population
        nonlocal current_time_scatter
        nonlocal current_time_golden
        nonlocal current_time_three_opt
        nonlocal current_time_prolog
        nonlocal current_stage_population_cost
        nonlocal current_stage_scatter_cost
        nonlocal current_stage_golden_cost
        nonlocal current_stage_three_opt_cost
        nonlocal current_stage_prolog_cost

        if current_folder is None or current_instance_name is None:
            return
        if current_optimal is None or current_current is None or current_gap is None:
            return

        current_folder.instances.append(
            InstanceResult(
                name=current_instance_name,
                optimal_cost=current_optimal,
                current_cost=current_current,
                gap=current_gap,
                nodes=current_nodes,
                time_population=current_time_population,
                time_scatter=current_time_scatter,
                time_golden=current_time_golden,
                time_three_opt=current_time_three_opt,
                time_prolog=current_time_prolog,
                stage_population_cost=current_stage_population_cost,
                stage_scatter_cost=current_stage_scatter_cost,
                stage_golden_cost=current_stage_golden_cost,
                stage_three_opt_cost=current_stage_three_opt_cost,
                stage_prolog_cost=current_stage_prolog_cost,
            )
        )
        current_instance_name = None
        current_optimal = None
        current_current = None
        current_gap = None
        current_nodes = None
        current_time_population = None
        current_time_scatter = None
        current_time_golden = None
        current_time_three_opt = None
        current_time_prolog = None
        current_stage_population_cost = None
        current_stage_scatter_cost = None
        current_stage_golden_cost = None
        current_stage_three_opt_cost = None
        current_stage_prolog_cost = None

    for raw_line in report_path.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip()
        if not line:
            continue

        folder_match = folder_re.match(line)
        if folder_match:
            flush_current_instance()
            current_folder = FolderResult(name=folder_match.group(1))
            folders.append(current_folder)
            current_instance_name = None
            current_optimal = None
            current_current = None
            current_gap = None
            current_nodes = None
            current_time_population = None
            current_time_scatter = None
            current_time_golden = None
            current_time_three_opt = None
            current_time_prolog = None
            current_stage_population_cost = None
            current_stage_scatter_cost = None
            current_stage_golden_cost = None
            current_stage_three_opt_cost = None
            current_stage_prolog_cost = None
            continue

        instance_match = instance_re.match(line)
        if instance_match:
            flush_current_instance()
            current_instance_name = instance_match.group(1)
            current_optimal = None
            current_current = None
            current_gap = None
            current_nodes = None
            current_time_population = None
            current_time_scatter = None
            current_time_golden = None
            current_time_three_opt = None
            current_time_prolog = None
            current_stage_population_cost = None
            current_stage_scatter_cost = None
            current_stage_golden_cost = None
            current_stage_three_opt_cost = None
            current_stage_prolog_cost = None
            continue

        optimal_match = optimal_re.match(line)
        if optimal_match and current_instance_name is not None:
            current_optimal = parse_number(optimal_match.group(1))
            continue

        current_match = current_re.match(line)
        if current_match and current_instance_name is not None:
            current_current = parse_number(current_match.group(1))
            continue

        gap_match = gap_re.match(line)
        if gap_match and current_instance_name is not None:
            current_gap = float(gap_match.group(1))
            continue

        nodes_match = nodes_re.match(line)
        if nodes_match and current_instance_name is not None:
            raw_nodes = nodes_match.group(1)
            current_nodes = int(raw_nodes) if raw_nodes.isdigit() else None
            continue

        time_population_match = time_population_re.match(line)
        if time_population_match and current_instance_name is not None:
            raw = time_population_match.group(1)
            current_time_population = float(raw[:-1]) if raw.endswith("s") else None
            continue

        time_scatter_match = time_scatter_re.match(line)
        if time_scatter_match and current_instance_name is not None:
            raw = time_scatter_match.group(1)
            current_time_scatter = float(raw[:-1]) if raw.endswith("s") else None
            continue

        time_golden_match = time_golden_re.match(line)
        if time_golden_match and current_instance_name is not None:
            raw = time_golden_match.group(1)
            current_time_golden = float(raw[:-1]) if raw.endswith("s") else None
            continue

        time_three_opt_match = time_three_opt_re.match(line)
        if time_three_opt_match and current_instance_name is not None:
            raw = time_three_opt_match.group(1)
            current_time_three_opt = float(raw[:-1]) if raw.endswith("s") else None
            continue

        time_prolog_match = time_prolog_re.match(line)
        if time_prolog_match and current_instance_name is not None:
            raw = time_prolog_match.group(1)
            current_time_prolog = float(raw[:-1]) if raw.endswith("s") else None
            continue

        stage_population_match = stage_population_re.match(line)
        if stage_population_match and current_instance_name is not None:
            raw = stage_population_match.group(1)
            current_stage_population_cost = parse_number(raw) if raw != "N/D" else None
            continue

        stage_scatter_match = stage_scatter_re.match(line)
        if stage_scatter_match and current_instance_name is not None:
            raw = stage_scatter_match.group(1)
            current_stage_scatter_cost = parse_number(raw) if raw != "N/D" else None
            continue

        stage_golden_match = stage_golden_re.match(line)
        if stage_golden_match and current_instance_name is not None:
            raw = stage_golden_match.group(1)
            current_stage_golden_cost = parse_number(raw) if raw != "N/D" else None
            continue

        stage_three_opt_match = stage_three_opt_re.match(line)
        if stage_three_opt_match and current_instance_name is not None:
            raw = stage_three_opt_match.group(1)
            current_stage_three_opt_cost = parse_number(raw) if raw != "N/D" else None
            continue

        stage_prolog_match = stage_prolog_re.match(line)
        if stage_prolog_match and current_instance_name is not None:
            raw = stage_prolog_match.group(1)
            current_stage_prolog_cost = parse_number(raw) if raw != "N/D" else None
            continue

        folder_summary_match = folder_summary_re.match(line)
        if folder_summary_match:
            flush_current_instance()
            summary_folder = folder_summary_match.group(1)
            summary_count = int(folder_summary_match.group(2))
            summary_gap = float(folder_summary_match.group(3))

            matching_folder = next((f for f in folders if f.name == summary_folder), None)
            if matching_folder is not None:
                matching_folder.reported_count = summary_count
                matching_folder.reported_avg_gap = summary_gap
            continue

        global_total_match = global_total_re.match(line)
        if global_total_match:
            flush_current_instance()
            global_summary.total_comparisons = int(global_total_match.group(1))
            continue

        global_gap_match = global_gap_re.match(line)
        if global_gap_match:
            flush_current_instance()
            global_summary.average_gap = float(global_gap_match.group(1))
            continue

    flush_current_instance()
    return folders, global_summary


def format_cost(value: float) -> str:
    return f"{value:,.2f}"


def format_optional_seconds(value: float | None) -> str:
    if value is None:
        return "N/D"
    return f"{value:.3f}"


def format_optional_int(value: int | None) -> str:
    if value is None:
        return "N/D"
    return str(value)


def format_optional_cost(value: float | None) -> str:
    if value is None:
        return "N/D"
    return format_cost(value)


def format_stage_cost_cell(prev_cost: float | None, stage_cost: float | None) -> str:
    """Formatea costo de etapa; en verde si bajó respecto a la etapa anterior (menor es mejor)."""
    if stage_cost is None:
        return "N/D"
    text = format_cost(stage_cost)
    if prev_cost is not None and stage_cost < prev_cost:
        return rf"\textcolor{{green!60!black}}{{{text}}}"
    return text


def pct_improvement(prev_value: float | None, next_value: float | None) -> float | None:
    if prev_value is None or next_value is None or prev_value <= 0:
        return None
    return ((prev_value - next_value) / prev_value) * 100.0


def build_latex(folders: list[FolderResult], global_summary: GlobalSummary) -> str:
    lines: list[str] = []
    lines.extend(
        [
            r"\documentclass[11pt]{article}",
            r"\usepackage[utf8]{inputenc}",
            r"\usepackage[T1]{fontenc}",
            r"\usepackage[spanish]{babel}",
            r"\usepackage{booktabs}",
            r"\usepackage{longtable}",
            r"\usepackage{xcolor}",
            r"\usepackage[a4paper,margin=2cm]{geometry}",
            r"",
            r"\begin{document}",
            r"\section*{Reporte Comparativo de Soluciones}",
            r"",
            r"\subsection*{Resumen por carpeta}",
            r"\begin{tabular}{lrr}",
            r"\toprule",
            r"Carpeta & Instancias & Gap promedio (\%) \\",
            r"\midrule",
        ]
    )

    for folder in folders:
        count = folder.reported_count if folder.reported_count is not None else len(folder.instances)
        avg_gap = (
            folder.reported_avg_gap
            if folder.reported_avg_gap is not None
            else (sum(i.gap for i in folder.instances) / len(folder.instances) if folder.instances else 0.0)
        )
        lines.append(
            f"{escape_latex(folder.name)} & {count} & {avg_gap:.4f} \\\\"
        )

    lines.extend([r"\bottomrule", r"\end{tabular}", r""])

    for folder in folders:
        lines.extend(
            [
                rf"\subsection*{{Carpeta {escape_latex(folder.name)}}}",
                r"\begin{longtable}{lrrrr}",
                r"\toprule",
                r"Instancia & Nodos & Costo óptimo & Costo actual & Gap (\%) \\",
                r"\midrule",
                r"\endfirsthead",
                r"\toprule",
                r"Instancia & Nodos & Costo óptimo & Costo actual & Gap (\%) \\",
                r"\midrule",
                r"\endhead",
            ]
        )

        for instance in folder.instances:
            lines.append(
                f"{escape_latex(instance.name)} & "
                f"{format_optional_int(instance.nodes)} & "
                f"{format_cost(instance.optimal_cost)} & "
                f"{format_cost(instance.current_cost)} & "
                f"{instance.gap:.4f} \\\\"
            )

        lines.extend(
            [
                r"\bottomrule",
                r"\end{longtable}",
            ]
        )

        count = folder.reported_count if folder.reported_count is not None else len(folder.instances)
        avg_gap = (
            folder.reported_avg_gap
            if folder.reported_avg_gap is not None
            else (sum(i.gap for i in folder.instances) / len(folder.instances) if folder.instances else 0.0)
        )
        lines.append(
            rf"\noindent\textbf{{Resumen carpeta:}} {count} instancias, gap promedio {avg_gap:.4f}\%."
        )
        lines.append("")
        lines.extend(
            [
                r"\noindent\textbf{Evolución del costo por etapa}",
                r"\begin{longtable}{lrrrrrr}",
                r"\toprule",
                r"Instancia & Población & Scatter & Golden & Prolog & 3-opt & Mejora total (\%) \\",
                r"\midrule",
                r"\endfirsthead",
                r"\toprule",
                r"Instancia & Población & Scatter & Golden & Prolog & 3-opt & Mejora total (\%) \\",
                r"\midrule",
                r"\endhead",
            ]
        )
        for instance in folder.instances:
            total_improvement = pct_improvement(
                instance.stage_population_cost, instance.stage_three_opt_cost
            )
            pop = instance.stage_population_cost
            scat = instance.stage_scatter_cost
            gold = instance.stage_golden_cost
            plog = instance.stage_prolog_cost
            topt = instance.stage_three_opt_cost
            lines.append(
                f"{escape_latex(instance.name)} & "
                f"{format_stage_cost_cell(None, pop)} & "
                f"{format_stage_cost_cell(pop, scat)} & "
                f"{format_stage_cost_cell(scat, gold)} & "
                f"{format_stage_cost_cell(gold, plog)} & "
                f"{format_stage_cost_cell(plog, topt)} & "
                f"{(f'{total_improvement:.4f}' if total_improvement is not None else 'N/D')} \\\\"
            )
        lines.extend([r"\bottomrule", r"\end{longtable}", r""])

        lines.extend(
            [
                r"\noindent\textbf{Tiempos por etapa (segundos)}",
                r"\begin{longtable}{lrrrrrr}",
                r"\toprule",
                r"Instancia & Población & Scatter & Golden & Prolog & 3-opt & Total parcial \\",
                r"\midrule",
                r"\endfirsthead",
                r"\toprule",
                r"Instancia & Población & Scatter & Golden & Prolog & 3-opt & Total parcial \\",
                r"\midrule",
                r"\endhead",
            ]
        )
        for instance in folder.instances:
            partial_total = None
            if all(
                t is not None
                for t in [
                    instance.time_population,
                    instance.time_scatter,
                    instance.time_golden,
                    instance.time_prolog,
                    instance.time_three_opt,
                ]
            ):
                partial_total = (
                    instance.time_population
                    + instance.time_scatter
                    + instance.time_golden
                    + instance.time_prolog
                    + instance.time_three_opt
                )
            lines.append(
                f"{escape_latex(instance.name)} & "
                f"{format_optional_seconds(instance.time_population)} & "
                f"{format_optional_seconds(instance.time_scatter)} & "
                f"{format_optional_seconds(instance.time_golden)} & "
                f"{format_optional_seconds(instance.time_prolog)} & "
                f"{format_optional_seconds(instance.time_three_opt)} & "
                f"{format_optional_seconds(partial_total)} \\\\"
            )
        lines.extend([r"\bottomrule", r"\end{longtable}", r""])

    lines.append(r"\subsection*{Resumen global}")
    lines.append(r"\begin{tabular}{lr}")
    lines.append(r"\toprule")
    lines.append(r"Métrica & Valor \\")
    lines.append(r"\midrule")
    if global_summary.total_comparisons is not None:
        lines.append(f"Total de comparaciones & {global_summary.total_comparisons} \\\\")
    if global_summary.average_gap is not None:
        lines.append(f"Gap promedio global (\\%) & {global_summary.average_gap:.4f} \\\\")
    lines.append(r"\bottomrule")
    lines.append(r"\end{tabular}")
    lines.append(r"")
    lines.append(r"\end{document}")
    lines.append("")
    return "\n".join(lines)


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Convierte comparisons_report.txt a tablas LaTeX."
    )
    parser.add_argument(
        "-i",
        "--input",
        default="comparisons_report.txt",
        help="Ruta del reporte de entrada.",
    )
    parser.add_argument(
        "-o",
        "--output",
        default="comparisons_report_tables.tex",
        help="Ruta del archivo LaTeX de salida.",
    )
    args = parser.parse_args()

    input_path = Path(args.input)
    output_path = Path(args.output)

    if not input_path.exists():
        raise FileNotFoundError(f"No existe el archivo de entrada: {input_path}")

    folders, global_summary = parse_report(input_path)
    latex_code = build_latex(folders, global_summary)
    output_path.write_text(latex_code, encoding="utf-8")

    total_instances = sum(len(folder.instances) for folder in folders)
    print(
        f"LaTeX generado en '{output_path}' con {len(folders)} carpetas y {total_instances} instancias."
    )


if __name__ == "__main__":
    main()
