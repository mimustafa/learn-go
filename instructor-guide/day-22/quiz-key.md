# Day 22 — Quiz Key

1. The remote side may commit the effect and the response may be lost, so the client sees a timeout despite success.
2. No. The map disappears at restart and cannot atomically coordinate with durable side effects.
3. A full bounded queue forces an explicit choice (block, reject, or persist) instead of allowing unlimited growth.
4. Intake stops first. Existing accepted work can then drain.
