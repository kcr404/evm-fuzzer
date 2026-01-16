// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract Constructor {
    uint public x;
    constructor(uint _x) {
        x = _x;
    }

    function invariant_check() public view returns (bool) {
        return x != 0;
    }
}
