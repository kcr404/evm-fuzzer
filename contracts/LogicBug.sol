// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract LogicBug {
    uint public count;

    function increment() external {
        count = count + 2; // BUG: Should be +1
    }

    function decrement() external {
        if (count > 0) count--;
    }

    // Invariant: Count should always be even? No, we want to prove it adds 2.
    // Invariant: count should be <= calls? Hard to track.
    // Let's use specific bug:
    // If count == 3, fail.
    // Init 0.
    // If we only add 2, we get 0, 2, 4, 6...
    // We can get 3 by: 2+2=4 -1 = 3.
    // So sequence: inc, inc, dec.
    // This requires mixing calls.
    function invariant_not_three() public view returns (bool) {
        return count != 3;
    }
}
