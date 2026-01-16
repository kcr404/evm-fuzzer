// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract UncheckedToken {
    mapping(address => uint256) public balances;
    uint256 public totalSupply;

    constructor() {
        totalSupply = 1000;
        balances[msg.sender] = 1000;
    }

    function transfer(address to, uint256 amount) external {
        // Bug: unchecked subtraction if using < 0.8.0 OR unchecked block
        // Since we are 0.8.0+, we need unchecked block to force bug
        unchecked {
            // Check balance
            require(balances[msg.sender] >= amount, "Insufficient balance");
            balances[msg.sender] -= amount;
            balances[to] += amount;
        }
    }

    // Buggy mint function allowing overflow? Or just simple transfer overflow?
    // Let's make a clear bug using unchecked arithmetic that violates invariant.
    
    function buggyBatchTransfer(address[] calldata receivers, uint256 value) external {
        unchecked {
            uint256 total = receivers.length * value;
            require(balances[msg.sender] >= total, "Insufficient balance");
            balances[msg.sender] -= total;
            
            for (uint i = 0; i < receivers.length; i++) {
                balances[receivers[i]] += value;
            }
        }
    }
    
    // Invariant: msg.sender's balance should be <= initial total supply if he is the only one...
    // Better invariant: Sum of balances == totalSupply.
    // NOTE: Iterating map is hard in invariant.
    // Let's use simple property: totalSupply should not change (not broken here).
    // Let's use: My balance should not wrap around to huge number.
    
    // If we pass many receivers, `receivers.length * value` might overflow and become small.
    // e.g. length = 2, value = MAX_UINT/2 + 1. Total = small.
    // Sender pays small. Receivers get HUGE.
    // Invariant: no one should have > totalSupply.
    
    function invariant_supply_integrity() public view returns (bool) {
        return balances[msg.sender] <= totalSupply; 
        // NOTE: this invariant only checks msg.sender (the fuzzer).
    }
}
