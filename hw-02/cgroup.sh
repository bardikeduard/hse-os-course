#!/bin/bash

# memory limit for cgroup (MB)
MEM_MB=128

# cpu limit for cgroup (%)
CPU_PERCENT=50

# cmd to execute in cgroup
STRESS_CMD=(stress --vm 1 --vm-bytes 256M --vm-hang 0)

# cgroup name
CGROUP_NAME="e_bardik_cgroup_demo_$$"

if [[ "${EUID}" -ne 0 ]]; then
    echo "script should be run from root"
    exit 1
fi


echo "creating cgroup ${CGROUP_NAME}"
cgcreate -g "cpu,memory:/${CGROUP_NAME}"

cleanup() {
    echo
    echo
    echo "deleting cgroup ${CGROUP_NAME}"
    cgdelete -g "cpu,memory:/${CGROUP_NAME}"
}
trap cleanup EXIT


MEM_BYTES=$(( MEM_MB * 1024 * 1024 ))
echo "setting cgroup memory limit ${MEM_MB} MB (${MEM_BYTES} bytes)..."
cgset -r memory.max="${MEM_BYTES}" "${CGROUP_NAME}"
cgset -r memory.high="${MEM_BYTES}" "${CGROUP_NAME}"
cgset -r memory.swap.max=0 "${CGROUP_NAME}"
cgset -r memory.swap.high=0 "${CGROUP_NAME}"


CPU_PERIOD_US=100000
CPU_QUOTA_US=$(( CPU_PERIOD_US * CPU_PERCENT / 100 ))
echo "setting cgroup CPU limit ${CPU_PERCENT}%"
cgset -r cpu.max="${CPU_QUOTA_US} ${CPU_PERIOD_US}" "${CGROUP_NAME}"


echo "running cmd in cgroup"
echo
echo

set +e
cgexec -g "cpu,memory:${CGROUP_NAME}" "${STRESS_CMD[@]}"
EXIT_CODE=$?
set -e

echo
echo
echo "cmd exited with code = ${EXIT_CODE}"
echo "dmesg log:"
echo
echo

if [[ ${EXIT_CODE} -ne 0 ]]; then
    dmesg | tac | fgrep -m1 -i -A 5 -B 5 "${CGROUP_NAME}" | tac
fi
