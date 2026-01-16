// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract OverflowTest {
    uint256 public x;

    function setX(uint256 _x) external {
        x = _x;
    }

    // Invariant: x should be less than 100
    // Fuzzer should easily find input > 100
    function invariant_x_lt_100() public view returns (bool) {
        return x < 100;
    }
}
