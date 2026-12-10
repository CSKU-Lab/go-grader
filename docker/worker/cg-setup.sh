#!/bin/bash
# Delegate a cgroup v2 subtree to isolate so the worker can run it with --cg.
#
# Scoped to THIS container's own cgroup (from /proc/self/cgroup). k3s runs the
# privileged worker in the HOST cgroup namespace: /sys/fs/cgroup there is the
# whole node's hierarchy and its root holds the node's processes (systemd, k3s).
# Never operate on /sys/fs/cgroup itself unless it is our own namespace root.
#
# Layout created under the container's cgroup:
#   init/     every process of this container (incl. the worker, via exec)
#   isolate/  isolate-cg-keeper; isolate creates box-N cgroups below it
set -euo pipefail

self=$(sed -n 's/^0:://p' /proc/self/cgroup)
[ -n "$self" ] || { echo "cg-setup: not on cgroup v2" >&2; exit 1; }
base=/sys/fs/cgroup${self%/}
# Re-entry (e.g. a restarted process that already lives in init/): use the parent.
[ "$(basename "$base")" = init ] && base=$(dirname "$base")
[ -w "$base/cgroup.procs" ] || { echo "cg-setup: $base is not writable" >&2; exit 1; }

mkdir -p "$base/init" "$base/isolate" /run/isolate

# cgroup v2 "no internal processes": controllers can only be delegated to
# children once this cgroup holds no processes itself.
for p in $(cat "$base/cgroup.procs"); do
	echo "$p" > "$base/init/cgroup.procs" 2>/dev/null || true
done
echo "+cpu +cpuset +memory +pids" > "$base/cgroup.subtree_control"

# Sandboxed programs must not spill past --cg-mem into swap.
echo 0 > "$base/isolate/memory.swap.max"
# Optional cap on all boxes together, so an out-of-memory kill caused by the
# boxes lands on a box and never on the worker (which lives in init/).
if [ -n "${ISOLATE_CG_MEMORY_MAX:-}" ]; then
	echo "$ISOLATE_CG_MEMORY_MAX" > "$base/isolate/memory.max"
fi

# The keeper takes the cgroup it runs in as isolate's root and records it in
# /run/isolate/cgroup, which config's `cg_root = auto:/run/isolate/cgroup` reads.
rm -f /run/isolate/cgroup
sh -c "echo \$\$ > '$base/isolate/cgroup.procs'; exec isolate-cg-keeper" &
for _ in $(seq 50); do
	[ -s /run/isolate/cgroup ] && break
	sleep 0.1
done
[ -s /run/isolate/cgroup ] || { echo "cg-setup: isolate-cg-keeper did not start" >&2; exit 1; }

echo "cg-setup: delegated $(cat /run/isolate/cgroup) (memory.max=$(cat "$base/isolate/memory.max"))"
