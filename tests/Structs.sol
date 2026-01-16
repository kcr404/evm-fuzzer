// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract Structs {
    struct Data {
        uint256 id;
        bytes32 val;
    }

    function process(Data calldata d) external {}

    function invariant_true() public view returns (bool) {
        return true;
    }
}
