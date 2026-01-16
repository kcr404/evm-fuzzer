// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SequenceBug {
    bool public flag1;
    bool public flag2;

    function step1() external {
        flag1 = true;
    }

    function step2() external {
        if (flag1) {
            flag2 = true;
        }
    }

    // Invariant: flag2 should never be true (requires step1 then step2)
    function invariant_safety() public view returns (bool) {
        return !flag2;
    }
}
