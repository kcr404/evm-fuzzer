// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract StateGame {
    uint256 public constant STATE_INIT = 0;
    uint256 public constant STATE_LEVEL1 = 1;
    uint256 public constant STATE_LEVEL2 = 2;
    uint256 public constant STATE_WON = 3;

    uint256 public currentState;

    function level1(uint256 magic) external {
        require(currentState == STATE_INIT, "Not init");
        if (magic == 42) {
            currentState = STATE_LEVEL1;
        }
    }

    function level2() external {
        require(currentState == STATE_LEVEL1, "Not level 1");
        currentState = STATE_LEVEL2;
    }

    function level3(bool flag) external {
        require(currentState == STATE_LEVEL2, "Not level 2");
        if (flag) {
            currentState = STATE_WON;
        }
    }

    // Invariant: Should never reach WON state (impossible unless sequence is found)
    function invariant_not_won() public view returns (bool) {
        return currentState != STATE_WON;
    }
}
