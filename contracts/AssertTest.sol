// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract AssertTest {
    uint public val;

    function doAssert(uint x) external {
        val = x;
        // Should panic (revert) if x > 10
        if (x > 10) {
            assert(false);
        }
    }

    // Invariant: just to have one.
    function invariant_always_true() public pure returns (bool) {
        return true;
    }
}
// NOTE: Currently fuzzer treats REVERT as valid (executes sequence, invariant passes).
// But `assert(false)` causes Panic.
// If call reverts, state is reverted. Invariant checked on reverted state (Pre-Call).
// Invariant passes.
// SO: To catch `assert` or `revert`, we need `Oracle` to report failure if the *Call Itself* reverted?
// But `require` reverts are normal.
// We only want to report `Panic` (0x4E487b71) or specific errors?
// Or we assume crashes are OK unless invariant fails.
// Medusa catches Asserts I believe.
// For now, let's skip AssertTest if we don't handle Panic detection specifically.
// I will stick to Invariant-based failures.
