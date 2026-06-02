import argparse
import os
from pathlib import Path

import plot_solution as ps


def find_vrp_file(instance_root: Path, solution_name: str) -> Path | None:
    solution_name = solution_name.lower()
    for vrp_path in instance_root.rglob('*.vrp'):
        if vrp_path.stem.lower() == solution_name:
            return vrp_path
    return None


def collect_solution_files(solution_dirs: list[Path]) -> list[Path]:
    solution_files = []
    for solution_dir in solution_dirs:
        if not solution_dir.exists():
            print(f"Warning: solution directory not found: {solution_dir}")
            continue
        solution_files.extend(sorted(solution_dir.glob('*.sol')))
    return solution_files


def ensure_output_dir(path: Path) -> None:
    if not path.exists():
        path.mkdir(parents=True, exist_ok=True)


def main() -> None:
    parser = argparse.ArgumentParser(description='Plot all VRP solutions in optimal_solutions and our_solutions.')
    parser.add_argument('--instance-root', default='data/instances', help='Root folder for VRP instance files')
    parser.add_argument('--output-root', default='plots/solution_plots', help='Root folder for saved plots')
    parser.add_argument('--dirs', nargs='+', default=['data/optimal_solutions', 'data/our_solutions'], help='Solution directories to process')
    parser.add_argument('--show', action='store_true', help='Display each plot interactively')
    parser.add_argument('--format', default='png', choices=['png', 'pdf', 'svg'], help='Output image format')
    parser.add_argument('--dry-run', action='store_true', help='Print file pairs without generating plots')

    args = parser.parse_args()

    instance_root = Path(args.instance_root)
    solution_dirs = [Path(d) for d in args.dirs]
    output_root = Path(args.output_root)

    if not instance_root.exists():
        raise SystemExit(f"Instance root not found: {instance_root}")

    solution_files = collect_solution_files(solution_dirs)
    if not solution_files:
        raise SystemExit('No solution files found to process.')

    total_processed = 0
    missing_instances = []

    for solution_path in solution_files:
        solution_name = solution_path.stem
        vrp_path = find_vrp_file(instance_root, solution_name)
        if vrp_path is None:
            missing_instances.append(solution_path)
            print(f"Missing VRP for solution: {solution_path}")
            continue

        output_dir = output_root / solution_path.parent.name
        ensure_output_dir(output_dir)
        output_file = output_dir / f"{solution_name}.{args.format}"

        print(f"Processing: {solution_path} -> {vrp_path} -> {output_file}")
        if args.dry_run:
            total_processed += 1
            continue

        ps.plot_solution(str(vrp_path), str(solution_path), output_path=str(output_file), show=args.show)
        total_processed += 1

    print(f"\nProcessed {total_processed} solution(s).")
    if missing_instances:
        print(f"{len(missing_instances)} solution(s) skipped because the matching VRP instance was not found.")


if __name__ == '__main__':
    main()
