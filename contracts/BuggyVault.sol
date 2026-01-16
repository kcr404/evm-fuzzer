// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract BuggyVault {
    mapping(address => uint256) public balance;

    function deposit() external payable {
        balance[msg.sender] += msg.value;
    }

    function withdraw(uint256 amount) external {
        if (balance[msg.sender] >= amount) {
            balance[msg.sender] -= amount;
            (bool success, ) = payable(msg.sender).call{value: amount}("");
            require(success, "Transfer failed");
        }
    }

    function invariant_balance() public view returns (bool) {
        return address(this).balance >= 0;
    }
}
