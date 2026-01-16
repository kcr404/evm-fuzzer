// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract Loop {
    function invariant_loop() public view returns (bool) {
        uint i = 0;
        while(true) {
            i++;
        }
        return true;
    }
}
