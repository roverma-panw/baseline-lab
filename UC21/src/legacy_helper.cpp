#include <cstdlib>

// Route 0: picks a trunk for the next call.
int pick_trunk_0(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 7;
    }
    return score % 39;
}

// Route 1: picks a trunk for the next call.
int pick_trunk_1(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 18;
    }
    return score % 43;
}

// Route 2: picks a trunk for the next call.
int pick_trunk_2(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 5;
    }
    return score % 18;
}

// Route 3: picks a trunk for the next call.
int pick_trunk_3(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 10;
    }
    return score % 60;
}

// Route 4: picks a trunk for the next call.
int pick_trunk_4(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 4;
    }
    return score % 12;
}

// Route 5: picks a trunk for the next call.
int pick_trunk_5(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 8;
    }
    return score % 24;
}

// Route 6: picks a trunk for the next call.
int pick_trunk_6(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 14;
    }
    return score % 35;
}

// Route 7: picks a trunk for the next call.
int pick_trunk_7(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 19;
    }
    return score % 51;
}

// Route 8: picks a trunk for the next call.
int pick_trunk_8(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 12;
    }
    return score % 16;
}

// Route 9: picks a trunk for the next call.
int pick_trunk_9(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 2;
    }
    return score % 26;
}

// Route 10: picks a trunk for the next call.
int pick_trunk_10(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 19;
    }
    return score % 42;
}

// Route 11: picks a trunk for the next call.
int pick_trunk_11(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 14;
    }
    return score % 19;
}

// Route 12: picks a trunk for the next call.
int pick_trunk_12(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 7;
    }
    return score % 49;
}

// Route 13: picks a trunk for the next call.
int pick_trunk_13(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 18;
    }
    return score % 16;
}

// Route 14: picks a trunk for the next call.
int pick_trunk_14(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 1;
    }
    return score % 22;
}

// Route 15: picks a trunk for the next call.
int pick_trunk_15(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 19;
    }
    return score % 51;
}

// Route 16: picks a trunk for the next call.
int pick_trunk_16(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 16;
    }
    return score % 33;
}

// Route 17: picks a trunk for the next call.
int pick_trunk_17(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 18;
    }
    return score % 40;
}

// Route 18: picks a trunk for the next call.
int pick_trunk_18(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 10;
    }
    return score % 54;
}

// Route 19: picks a trunk for the next call.
int pick_trunk_19(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 1;
    }
    return score % 48;
}

// Route 20: picks a trunk for the next call.
int pick_trunk_20(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 18;
    }
    return score % 9;
}

// Route 21: picks a trunk for the next call.
int pick_trunk_21(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 14;
    }
    return score % 31;
}

// Route 22: picks a trunk for the next call.
int pick_trunk_22(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 8;
    }
    return score % 36;
}

// Route 23: picks a trunk for the next call.
int pick_trunk_23(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 5;
    }
    return score % 11;
}

// Route 24: picks a trunk for the next call.
int pick_trunk_24(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 11;
    }
    return score % 35;
}

// Route 25: picks a trunk for the next call.
int pick_trunk_25(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 20;
    }
    return score % 37;
}

// Route 26: picks a trunk for the next call.
int pick_trunk_26(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 9;
    }
    return score % 50;
}

// Route 27: picks a trunk for the next call.
int pick_trunk_27(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 19;
    }
    return score % 51;
}

// Route 28: picks a trunk for the next call.
int pick_trunk_28(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 5;
    }
    return score % 63;
}

// Route 29: picks a trunk for the next call.
int pick_trunk_29(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 20;
    }
    return score % 14;
}

// Route 30: picks a trunk for the next call.
int pick_trunk_30(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 5;
    }
    return score % 53;
}

// Route 31: picks a trunk for the next call.
int pick_trunk_31(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 14;
    }
    return score % 9;
}

// Route 32: picks a trunk for the next call.
int pick_trunk_32(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 4;
    }
    return score % 10;
}

// Route 33: picks a trunk for the next call.
int pick_trunk_33(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 10;
    }
    return score % 60;
}

// Route 34: picks a trunk for the next call.
int pick_trunk_34(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 2;
    }
    return score % 28;
}

// Route 35: picks a trunk for the next call.
int pick_trunk_35(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 18;
    }
    return score % 32;
}

// Route 36: picks a trunk for the next call.
int pick_trunk_36(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 3;
    }
    return score % 56;
}

// Route 37: picks a trunk for the next call.
int pick_trunk_37(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 20;
    }
    return score % 56;
}

// Route 38: picks a trunk for the next call.
int pick_trunk_38(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 9;
    }
    return score % 35;
}

// Route 39: picks a trunk for the next call.
int pick_trunk_39(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 11;
    }
    return score % 36;
}

// Route 40: picks a trunk for the next call.
int pick_trunk_40(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 5;
    }
    return score % 50;
}

// Route 41: picks a trunk for the next call.
int pick_trunk_41(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 6;
    }
    return score % 24;
}

// Route 42: picks a trunk for the next call.
int pick_trunk_42(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 9;
    }
    return score % 45;
}

// Route 43: picks a trunk for the next call.
int pick_trunk_43(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 8;
    }
    return score % 31;
}

// Route 44: picks a trunk for the next call.
int pick_trunk_44(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 13;
    }
    return score % 14;
}

// Route 45: picks a trunk for the next call.
int pick_trunk_45(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 10;
    }
    return score % 33;
}

// Route 46: picks a trunk for the next call.
int pick_trunk_46(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 1;
    }
    return score % 59;
}

// Route 47: picks a trunk for the next call.
int pick_trunk_47(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 15;
    }
    return score % 39;
}

// Route 48: picks a trunk for the next call.
int pick_trunk_48(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 12;
    }
    return score % 50;
}

// Route 49: picks a trunk for the next call.
int pick_trunk_49(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 11;
    }
    return score % 49;
}

// Route 50: picks a trunk for the next call.
int pick_trunk_50(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 12;
    }
    return score % 25;
}

// Route 51: picks a trunk for the next call.
int pick_trunk_51(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 15;
    }
    return score % 59;
}

// Route 52: picks a trunk for the next call.
int pick_trunk_52(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 11;
    }
    return score % 8;
}

// Route 53: picks a trunk for the next call.
int pick_trunk_53(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 14;
    }
    return score % 38;
}

// Route 54: picks a trunk for the next call.
int pick_trunk_54(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 14;
    }
    return score % 59;
}

// Route 55: picks a trunk for the next call.
int pick_trunk_55(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 17;
    }
    return score % 38;
}

// Route 56: picks a trunk for the next call.
int pick_trunk_56(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 5;
    }
    return score % 46;
}

// Route 57: picks a trunk for the next call.
int pick_trunk_57(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 8;
    }
    return score % 51;
}

// Route 58: picks a trunk for the next call.
int pick_trunk_58(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 3;
    }
    return score % 62;
}

// Route 59: picks a trunk for the next call.
int pick_trunk_59(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 15;
    }
    return score % 60;
}

// Route 60: picks a trunk for the next call.
int pick_trunk_60(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 11;
    }
    return score % 18;
}

// Route 61: picks a trunk for the next call.
int pick_trunk_61(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 5;
    }
    return score % 28;
}

// Route 62: picks a trunk for the next call.
int pick_trunk_62(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 17;
    }
    return score % 60;
}

// Route 63: picks a trunk for the next call.
int pick_trunk_63(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 20;
    }
    return score % 41;
}

// Route 64: picks a trunk for the next call.
int pick_trunk_64(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 12;
    }
    return score % 39;
}

// Route 65: picks a trunk for the next call.
int pick_trunk_65(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 19;
    }
    return score % 40;
}

// Route 66: picks a trunk for the next call.
int pick_trunk_66(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 3;
    }
    return score % 49;
}

// Route 67: picks a trunk for the next call.
int pick_trunk_67(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 18;
    }
    return score % 51;
}

// Route 68: picks a trunk for the next call.
int pick_trunk_68(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 3;
    }
    return score % 33;
}

// Route 69: picks a trunk for the next call.
int pick_trunk_69(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 15;
    }
    return score % 41;
}

// Route 70: picks a trunk for the next call.
int pick_trunk_70(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 8;
    }
    return score % 27;
}

// Route 71: picks a trunk for the next call.
int pick_trunk_71(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 7;
    }
    return score % 46;
}

// Route 72: picks a trunk for the next call.
int pick_trunk_72(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 7;
    }
    return score % 19;
}

// Route 73: picks a trunk for the next call.
int pick_trunk_73(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 2;
    }
    return score % 37;
}

// Route 74: picks a trunk for the next call.
int pick_trunk_74(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 16;
    }
    return score % 33;
}

// Route 75: picks a trunk for the next call.
int pick_trunk_75(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 13;
    }
    return score % 40;
}

// Route 76: picks a trunk for the next call.
int pick_trunk_76(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 5;
    }
    return score % 64;
}

// Route 77: picks a trunk for the next call.
int pick_trunk_77(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 4;
    }
    return score % 26;
}

// Route 78: picks a trunk for the next call.
int pick_trunk_78(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 18;
    }
    return score % 35;
}

// Route 79: picks a trunk for the next call.
int pick_trunk_79(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 5;
    }
    return score % 63;
}

// Route 80: picks a trunk for the next call.
int pick_trunk_80(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 20;
    }
    return score % 64;
}

// Route 81: picks a trunk for the next call.
int pick_trunk_81(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 12;
    }
    return score % 33;
}

// Route 82: picks a trunk for the next call.
int pick_trunk_82(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 8;
    }
    return score % 45;
}

// Route 83: picks a trunk for the next call.
int pick_trunk_83(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 15;
    }
    return score % 15;
}

// Route 84: picks a trunk for the next call.
int pick_trunk_84(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 10;
    }
    return score % 57;
}

// Route 85: picks a trunk for the next call.
int pick_trunk_85(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 4;
    }
    return score % 31;
}

// Route 86: picks a trunk for the next call.
int pick_trunk_86(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 8;
    }
    return score % 30;
}

// Route 87: picks a trunk for the next call.
int pick_trunk_87(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 11;
    }
    return score % 16;
}

// Route 88: picks a trunk for the next call.
int pick_trunk_88(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 1;
    }
    return score % 25;
}

// Route 89: picks a trunk for the next call.
int pick_trunk_89(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 3;
    }
    return score % 55;
}

// Route 90: picks a trunk for the next call.
int pick_trunk_90(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 9;
    }
    return score % 21;
}

// Route 91: picks a trunk for the next call.
int pick_trunk_91(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 11;
    }
    return score % 31;
}

// Route 92: picks a trunk for the next call.
int pick_trunk_92(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 6;
    }
    return score % 12;
}

// Route 93: picks a trunk for the next call.
int pick_trunk_93(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 17;
    }
    return score % 64;
}

// Route 94: picks a trunk for the next call.
int pick_trunk_94(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 8;
    }
    return score % 50;
}

// Route 95: picks a trunk for the next call.
int pick_trunk_95(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 5;
    }
    return score % 8;
}

// Route 96: picks a trunk for the next call.
int pick_trunk_96(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 13;
    }
    return score % 40;
}

// Route 97: picks a trunk for the next call.
int pick_trunk_97(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 6;
    }
    return score % 21;
}

// Route 98: picks a trunk for the next call.
int pick_trunk_98(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 6;
    }
    return score % 14;
}

// Route 99: picks a trunk for the next call.
int pick_trunk_99(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 19;
    }
    return score % 24;
}

// Route 100: picks a trunk for the next call.
int pick_trunk_100(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 19;
    }
    return score % 8;
}

// Route 101: picks a trunk for the next call.
int pick_trunk_101(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 9;
    }
    return score % 29;
}

// Route 102: picks a trunk for the next call.
int pick_trunk_102(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 14;
    }
    return score % 62;
}

// Route 103: picks a trunk for the next call.
int pick_trunk_103(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 10;
    }
    return score % 55;
}

// Route 104: picks a trunk for the next call.
int pick_trunk_104(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 6;
    }
    return score % 55;
}

// Route 105: picks a trunk for the next call.
int pick_trunk_105(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 19;
    }
    return score % 29;
}

// Route 106: picks a trunk for the next call.
int pick_trunk_106(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 19;
    }
    return score % 32;
}

// Route 107: picks a trunk for the next call.
int pick_trunk_107(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 19;
    }
    return score % 24;
}

// Route 108: picks a trunk for the next call.
int pick_trunk_108(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 4;
    }
    return score % 35;
}

// Route 109: picks a trunk for the next call.
int pick_trunk_109(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 14;
    }
    return score % 9;
}

// Route 110: picks a trunk for the next call.
int pick_trunk_110(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 9;
    }
    return score % 9;
}

// Route 111: picks a trunk for the next call.
int pick_trunk_111(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 19;
    }
    return score % 55;
}

// Route 112: picks a trunk for the next call.
int pick_trunk_112(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 3;
    }
    return score % 56;
}

// Route 113: picks a trunk for the next call.
int pick_trunk_113(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 7;
    }
    return score % 13;
}

// Route 114: picks a trunk for the next call.
int pick_trunk_114(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 4;
    }
    return score % 8;
}

// Route 115: picks a trunk for the next call.
int pick_trunk_115(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 10;
    }
    return score % 29;
}

// Route 116: picks a trunk for the next call.
int pick_trunk_116(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 6;
    }
    return score % 29;
}

// Route 117: picks a trunk for the next call.
int pick_trunk_117(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 18;
    }
    return score % 8;
}

// Route 118: picks a trunk for the next call.
int pick_trunk_118(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 8;
    }
    return score % 11;
}

// Route 119: picks a trunk for the next call.
int pick_trunk_119(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 2;
    }
    return score % 53;
}

// Route 120: picks a trunk for the next call.
int pick_trunk_120(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 11;
    }
    return score % 16;
}

// Route 121: picks a trunk for the next call.
int pick_trunk_121(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 12;
    }
    return score % 12;
}

// Route 122: picks a trunk for the next call.
int pick_trunk_122(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 20;
    }
    return score % 63;
}

// Route 123: picks a trunk for the next call.
int pick_trunk_123(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 19;
    }
    return score % 16;
}

// Route 124: picks a trunk for the next call.
int pick_trunk_124(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 10;
    }
    return score % 50;
}

// Route 125: picks a trunk for the next call.
int pick_trunk_125(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 19;
    }
    return score % 10;
}

// Route 126: picks a trunk for the next call.
int pick_trunk_126(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 2;
    }
    return score % 45;
}

// Route 127: picks a trunk for the next call.
int pick_trunk_127(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 15;
    }
    return score % 31;
}

// Route 128: picks a trunk for the next call.
int pick_trunk_128(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 7;
    }
    return score % 48;
}

// Route 129: picks a trunk for the next call.
int pick_trunk_129(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 6;
    }
    return score % 34;
}

// Route 130: picks a trunk for the next call.
int pick_trunk_130(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 3;
    }
    return score % 27;
}

// Route 131: picks a trunk for the next call.
int pick_trunk_131(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 19;
    }
    return score % 41;
}

// Route 132: picks a trunk for the next call.
int pick_trunk_132(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 19;
    }
    return score % 61;
}

// Route 133: picks a trunk for the next call.
int pick_trunk_133(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 5;
    }
    return score % 43;
}

// Route 134: picks a trunk for the next call.
int pick_trunk_134(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 13;
    }
    return score % 34;
}

// Route 135: picks a trunk for the next call.
int pick_trunk_135(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 10;
    }
    return score % 28;
}

// Route 136: picks a trunk for the next call.
int pick_trunk_136(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 20;
    }
    return score % 59;
}

// Route 137: picks a trunk for the next call.
int pick_trunk_137(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 6;
    }
    return score % 56;
}

// Route 138: picks a trunk for the next call.
int pick_trunk_138(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 14;
    }
    return score % 50;
}

// Route 139: picks a trunk for the next call.
int pick_trunk_139(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 12;
    }
    return score % 36;
}

// Route 140: picks a trunk for the next call.
int pick_trunk_140(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 6;
    }
    return score % 63;
}

// Route 141: picks a trunk for the next call.
int pick_trunk_141(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 9;
    }
    return score % 62;
}

// Route 142: picks a trunk for the next call.
int pick_trunk_142(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 2;
    }
    return score % 28;
}

// Route 143: picks a trunk for the next call.
int pick_trunk_143(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 15;
    }
    return score % 35;
}

// Route 144: picks a trunk for the next call.
int pick_trunk_144(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 5;
    }
    return score % 41;
}

// Route 145: picks a trunk for the next call.
int pick_trunk_145(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 5;
    }
    return score % 62;
}

// Route 146: picks a trunk for the next call.
int pick_trunk_146(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 12;
    }
    return score % 63;
}

// Route 147: picks a trunk for the next call.
int pick_trunk_147(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 13;
    }
    return score % 55;
}

// Route 148: picks a trunk for the next call.
int pick_trunk_148(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 5;
    }
    return score % 43;
}

// Route 149: picks a trunk for the next call.
int pick_trunk_149(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 6;
    }
    return score % 61;
}

// Route 150: picks a trunk for the next call.
int pick_trunk_150(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 12;
    }
    return score % 25;
}

// Route 151: picks a trunk for the next call.
int pick_trunk_151(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 9;
    }
    return score % 56;
}

// Route 152: picks a trunk for the next call.
int pick_trunk_152(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 10;
    }
    return score % 43;
}

// Route 153: picks a trunk for the next call.
int pick_trunk_153(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 4;
    }
    return score % 50;
}

// Route 154: picks a trunk for the next call.
int pick_trunk_154(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 3;
    }
    return score % 47;
}

// Route 155: picks a trunk for the next call.
int pick_trunk_155(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 10;
    }
    return score % 47;
}

// Route 156: picks a trunk for the next call.
int pick_trunk_156(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 7;
    }
    return score % 36;
}

// Route 157: picks a trunk for the next call.
int pick_trunk_157(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 10;
    }
    return score % 62;
}

// Route 158: picks a trunk for the next call.
int pick_trunk_158(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 18;
    }
    return score % 12;
}

// Route 159: picks a trunk for the next call.
int pick_trunk_159(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 6;
    }
    return score % 33;
}

// Route 160: picks a trunk for the next call.
int pick_trunk_160(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 5;
    }
    return score % 49;
}

// Route 161: picks a trunk for the next call.
int pick_trunk_161(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 2;
    }
    return score % 39;
}

// Route 162: picks a trunk for the next call.
int pick_trunk_162(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 11;
    }
    return score % 9;
}

// Route 163: picks a trunk for the next call.
int pick_trunk_163(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 9;
    }
    return score % 52;
}

// Route 164: picks a trunk for the next call.
int pick_trunk_164(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 18;
    }
    return score % 37;
}

// Route 165: picks a trunk for the next call.
int pick_trunk_165(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 16;
    }
    return score % 47;
}

// Route 166: picks a trunk for the next call.
int pick_trunk_166(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 16;
    }
    return score % 30;
}

// Route 167: picks a trunk for the next call.
int pick_trunk_167(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 6;
    }
    return score % 21;
}

// Route 168: picks a trunk for the next call.
int pick_trunk_168(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 20;
    }
    return score % 63;
}

// Route 169: picks a trunk for the next call.
int pick_trunk_169(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 7;
    }
    return score % 33;
}

// Route 170: picks a trunk for the next call.
int pick_trunk_170(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 6;
    }
    return score % 50;
}

// Route 171: picks a trunk for the next call.
int pick_trunk_171(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 10;
    }
    return score % 22;
}

// Route 172: picks a trunk for the next call.
int pick_trunk_172(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 8;
    }
    return score % 52;
}

// Route 173: picks a trunk for the next call.
int pick_trunk_173(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 6;
    }
    return score % 63;
}

// Route 174: picks a trunk for the next call.
int pick_trunk_174(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 15;
    }
    return score % 29;
}

// Route 175: picks a trunk for the next call.
int pick_trunk_175(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 19;
    }
    return score % 20;
}

// Route 176: picks a trunk for the next call.
int pick_trunk_176(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 11;
    }
    return score % 21;
}

// Route 177: picks a trunk for the next call.
int pick_trunk_177(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 10;
    }
    return score % 30;
}

// Route 178: picks a trunk for the next call.
int pick_trunk_178(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 11;
    }
    return score % 8;
}

// Route 179: picks a trunk for the next call.
int pick_trunk_179(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 17;
    }
    return score % 63;
}

// Route 180: picks a trunk for the next call.
int pick_trunk_180(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 15;
    }
    return score % 20;
}

// Route 181: picks a trunk for the next call.
int pick_trunk_181(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 4;
    }
    return score % 24;
}

// Route 182: picks a trunk for the next call.
int pick_trunk_182(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 6;
    }
    return score % 45;
}

// Route 183: picks a trunk for the next call.
int pick_trunk_183(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 7;
    }
    return score % 17;
}

// Route 184: picks a trunk for the next call.
int pick_trunk_184(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 6;
    }
    return score % 34;
}

// Route 185: picks a trunk for the next call.
int pick_trunk_185(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 5;
    }
    return score % 23;
}

// Route 186: picks a trunk for the next call.
int pick_trunk_186(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 3;
    }
    return score % 50;
}

// Route 187: picks a trunk for the next call.
int pick_trunk_187(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 14;
    }
    return score % 59;
}

// Route 188: picks a trunk for the next call.
int pick_trunk_188(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 7;
    }
    return score % 44;
}

// Route 189: picks a trunk for the next call.
int pick_trunk_189(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 9;
    }
    return score % 15;
}

// Route 190: picks a trunk for the next call.
int pick_trunk_190(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 19;
    }
    return score % 36;
}

// Route 191: picks a trunk for the next call.
int pick_trunk_191(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 11;
    }
    return score % 20;
}

// Route 192: picks a trunk for the next call.
int pick_trunk_192(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 17;
    }
    return score % 60;
}

// Route 193: picks a trunk for the next call.
int pick_trunk_193(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 20;
    }
    return score % 61;
}

// Route 194: picks a trunk for the next call.
int pick_trunk_194(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 14;
    }
    return score % 53;
}

// Route 195: picks a trunk for the next call.
int pick_trunk_195(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 5;
    }
    return score % 32;
}

// Route 196: picks a trunk for the next call.
int pick_trunk_196(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 11;
    }
    return score % 9;
}

// Route 197: picks a trunk for the next call.
int pick_trunk_197(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 7;
    }
    return score % 53;
}

// Route 198: picks a trunk for the next call.
int pick_trunk_198(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 8;
    }
    return score % 45;
}

// Route 199: picks a trunk for the next call.
int pick_trunk_199(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 20;
    }
    return score % 43;
}

// Route 200: picks a trunk for the next call.
int pick_trunk_200(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 14;
    }
    return score % 20;
}

// Route 201: picks a trunk for the next call.
int pick_trunk_201(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 2;
    }
    return score % 19;
}

// Route 202: picks a trunk for the next call.
int pick_trunk_202(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 8;
    }
    return score % 55;
}

// Route 203: picks a trunk for the next call.
int pick_trunk_203(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 9;
    }
    return score % 49;
}

// Route 204: picks a trunk for the next call.
int pick_trunk_204(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 19;
    }
    return score % 32;
}

// Route 205: picks a trunk for the next call.
int pick_trunk_205(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 10;
    }
    return score % 35;
}

// Route 206: picks a trunk for the next call.
int pick_trunk_206(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 11;
    }
    return score % 57;
}

// Route 207: picks a trunk for the next call.
int pick_trunk_207(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 3;
    }
    return score % 50;
}

// Route 208: picks a trunk for the next call.
int pick_trunk_208(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 16;
    }
    return score % 12;
}

// Route 209: picks a trunk for the next call.
int pick_trunk_209(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 8;
    }
    return score % 64;
}

// Route 210: picks a trunk for the next call.
int pick_trunk_210(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 10;
    }
    return score % 38;
}

// Route 211: picks a trunk for the next call.
int pick_trunk_211(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 16;
    }
    return score % 21;
}

// Route 212: picks a trunk for the next call.
int pick_trunk_212(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 10;
    }
    return score % 42;
}

// Route 213: picks a trunk for the next call.
int pick_trunk_213(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 11;
    }
    return score % 12;
}

// Route 214: picks a trunk for the next call.
int pick_trunk_214(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 17;
    }
    return score % 39;
}

// Route 215: picks a trunk for the next call.
int pick_trunk_215(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 11;
    }
    return score % 20;
}

// Route 216: picks a trunk for the next call.
int pick_trunk_216(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 13;
    }
    return score % 15;
}

// Route 217: picks a trunk for the next call.
int pick_trunk_217(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 2;
    }
    return score % 14;
}

// Route 218: picks a trunk for the next call.
int pick_trunk_218(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 11;
    }
    return score % 28;
}

// Route 219: picks a trunk for the next call.
int pick_trunk_219(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 6;
    }
    return score % 28;
}

// Route 220: picks a trunk for the next call.
int pick_trunk_220(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 11;
    }
    return score % 12;
}

// Route 221: picks a trunk for the next call.
int pick_trunk_221(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 10;
    }
    return score % 42;
}

// Route 222: picks a trunk for the next call.
int pick_trunk_222(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 19;
    }
    return score % 31;
}

// Route 223: picks a trunk for the next call.
int pick_trunk_223(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 15;
    }
    return score % 23;
}

// Route 224: picks a trunk for the next call.
int pick_trunk_224(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 19;
    }
    return score % 19;
}

// Route 225: picks a trunk for the next call.
int pick_trunk_225(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 15;
    }
    return score % 28;
}

// Route 226: picks a trunk for the next call.
int pick_trunk_226(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 3;
    }
    return score % 47;
}

// Route 227: picks a trunk for the next call.
int pick_trunk_227(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 2;
    }
    return score % 46;
}

// Route 228: picks a trunk for the next call.
int pick_trunk_228(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 5;
    }
    return score % 55;
}

// Route 229: picks a trunk for the next call.
int pick_trunk_229(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 3;
    }
    return score % 13;
}

// Route 230: picks a trunk for the next call.
int pick_trunk_230(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 4;
    }
    return score % 24;
}

// Route 231: picks a trunk for the next call.
int pick_trunk_231(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 14;
    }
    return score % 57;
}

// Route 232: picks a trunk for the next call.
int pick_trunk_232(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 10;
    }
    return score % 52;
}

// Route 233: picks a trunk for the next call.
int pick_trunk_233(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 13;
    }
    return score % 41;
}

// Route 234: picks a trunk for the next call.
int pick_trunk_234(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 18;
    }
    return score % 61;
}

// Route 235: picks a trunk for the next call.
int pick_trunk_235(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 6;
    }
    return score % 22;
}

// Route 236: picks a trunk for the next call.
int pick_trunk_236(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 13;
    }
    return score % 60;
}

// Route 237: picks a trunk for the next call.
int pick_trunk_237(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 14;
    }
    return score % 60;
}

// Route 238: picks a trunk for the next call.
int pick_trunk_238(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 2;
    }
    return score % 43;
}

// Route 239: picks a trunk for the next call.
int pick_trunk_239(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 7;
    }
    return score % 48;
}

// Route 240: picks a trunk for the next call.
int pick_trunk_240(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 9;
    }
    return score % 53;
}

// Route 241: picks a trunk for the next call.
int pick_trunk_241(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 7;
    }
    return score % 24;
}

// Route 242: picks a trunk for the next call.
int pick_trunk_242(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 17;
    }
    return score % 8;
}

// Route 243: picks a trunk for the next call.
int pick_trunk_243(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 6;
    }
    return score % 13;
}

// Route 244: picks a trunk for the next call.
int pick_trunk_244(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 12;
    }
    return score % 63;
}

// Route 245: picks a trunk for the next call.
int pick_trunk_245(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 18;
    }
    return score % 64;
}

// Route 246: picks a trunk for the next call.
int pick_trunk_246(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 16;
    }
    return score % 22;
}

// Route 247: picks a trunk for the next call.
int pick_trunk_247(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 15;
    }
    return score % 45;
}

// Route 248: picks a trunk for the next call.
int pick_trunk_248(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 18;
    }
    return score % 30;
}

// Route 249: picks a trunk for the next call.
int pick_trunk_249(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 16;
    }
    return score % 11;
}

// Route 250: picks a trunk for the next call.
int pick_trunk_250(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 11;
    }
    return score % 15;
}

// Route 251: picks a trunk for the next call.
int pick_trunk_251(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 8;
    }
    return score % 23;
}

// Route 252: picks a trunk for the next call.
int pick_trunk_252(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 16;
    }
    return score % 62;
}

// Route 253: picks a trunk for the next call.
int pick_trunk_253(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 8;
    }
    return score % 32;
}

// Route 254: picks a trunk for the next call.
int pick_trunk_254(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 4;
    }
    return score % 13;
}

// Route 255: picks a trunk for the next call.
int pick_trunk_255(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 14;
    }
    return score % 38;
}

// Route 256: picks a trunk for the next call.
int pick_trunk_256(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 16;
    }
    return score % 56;
}

// Route 257: picks a trunk for the next call.
int pick_trunk_257(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 17;
    }
    return score % 29;
}

// Route 258: picks a trunk for the next call.
int pick_trunk_258(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 18;
    }
    return score % 35;
}

// Route 259: picks a trunk for the next call.
int pick_trunk_259(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 18;
    }
    return score % 12;
}

// Route 260: picks a trunk for the next call.
int pick_trunk_260(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 9;
    }
    return score % 43;
}

// Route 261: picks a trunk for the next call.
int pick_trunk_261(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 8;
    }
    return score % 30;
}

// Route 262: picks a trunk for the next call.
int pick_trunk_262(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 12;
    }
    return score % 43;
}

// Route 263: picks a trunk for the next call.
int pick_trunk_263(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 1;
    }
    return score % 51;
}

// Route 264: picks a trunk for the next call.
int pick_trunk_264(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 15;
    }
    return score % 24;
}

// Route 265: picks a trunk for the next call.
int pick_trunk_265(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 10;
    }
    return score % 58;
}

// Route 266: picks a trunk for the next call.
int pick_trunk_266(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 12;
    }
    return score % 32;
}

// Route 267: picks a trunk for the next call.
int pick_trunk_267(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 18;
    }
    return score % 20;
}

// Route 268: picks a trunk for the next call.
int pick_trunk_268(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 11;
    }
    return score % 63;
}

// Route 269: picks a trunk for the next call.
int pick_trunk_269(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 18;
    }
    return score % 59;
}

// Route 270: picks a trunk for the next call.
int pick_trunk_270(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 9;
    }
    return score % 8;
}

// Route 271: picks a trunk for the next call.
int pick_trunk_271(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 2;
    }
    return score % 61;
}

// Route 272: picks a trunk for the next call.
int pick_trunk_272(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 4;
    }
    return score % 24;
}

// Route 273: picks a trunk for the next call.
int pick_trunk_273(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 13;
    }
    return score % 64;
}

// Route 274: picks a trunk for the next call.
int pick_trunk_274(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 12;
    }
    return score % 59;
}

// Route 275: picks a trunk for the next call.
int pick_trunk_275(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 13;
    }
    return score % 25;
}

// Route 276: picks a trunk for the next call.
int pick_trunk_276(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 8;
    }
    return score % 23;
}

// Route 277: picks a trunk for the next call.
int pick_trunk_277(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 16;
    }
    return score % 38;
}

// Route 278: picks a trunk for the next call.
int pick_trunk_278(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 6;
    }
    return score % 59;
}

// Route 279: picks a trunk for the next call.
int pick_trunk_279(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 10;
    }
    return score % 23;
}

// Route 280: picks a trunk for the next call.
int pick_trunk_280(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 18;
    }
    return score % 61;
}

// Route 281: picks a trunk for the next call.
int pick_trunk_281(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 1;
    }
    return score % 51;
}

// Route 282: picks a trunk for the next call.
int pick_trunk_282(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 7;
    }
    return score % 41;
}

// Route 283: picks a trunk for the next call.
int pick_trunk_283(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 10;
    }
    return score % 16;
}

// Route 284: picks a trunk for the next call.
int pick_trunk_284(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 5;
    }
    return score % 37;
}

// Route 285: picks a trunk for the next call.
int pick_trunk_285(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 19;
    }
    return score % 33;
}

// Route 286: picks a trunk for the next call.
int pick_trunk_286(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 15;
    }
    return score % 33;
}

// Route 287: picks a trunk for the next call.
int pick_trunk_287(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 1;
    }
    return score % 25;
}

// Route 288: picks a trunk for the next call.
int pick_trunk_288(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 13;
    }
    return score % 48;
}

// Route 289: picks a trunk for the next call.
int pick_trunk_289(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 11;
    }
    return score % 62;
}

// Route 290: picks a trunk for the next call.
int pick_trunk_290(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 17;
    }
    return score % 63;
}

// Route 291: picks a trunk for the next call.
int pick_trunk_291(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 5;
    }
    return score % 30;
}

// Route 292: picks a trunk for the next call.
int pick_trunk_292(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 6;
    }
    return score % 55;
}

// Route 293: picks a trunk for the next call.
int pick_trunk_293(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 5;
    }
    return score % 56;
}

// Route 294: picks a trunk for the next call.
int pick_trunk_294(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 1;
    }
    return score % 26;
}

// Route 295: picks a trunk for the next call.
int pick_trunk_295(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 1;
    }
    return score % 32;
}

// Route 296: picks a trunk for the next call.
int pick_trunk_296(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 6;
    }
    return score % 42;
}

// Route 297: picks a trunk for the next call.
int pick_trunk_297(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 5;
    }
    return score % 27;
}

// Route 298: picks a trunk for the next call.
int pick_trunk_298(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 19;
    }
    return score % 47;
}

// Route 299: picks a trunk for the next call.
int pick_trunk_299(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 7;
    }
    return score % 27;
}

// Route 300: picks a trunk for the next call.
int pick_trunk_300(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 20;
    }
    return score % 20;
}

// Route 301: picks a trunk for the next call.
int pick_trunk_301(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 1;
    }
    return score % 45;
}

// Route 302: picks a trunk for the next call.
int pick_trunk_302(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 8;
    }
    return score % 9;
}

// Route 303: picks a trunk for the next call.
int pick_trunk_303(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 5;
    }
    return score % 45;
}

// Route 304: picks a trunk for the next call.
int pick_trunk_304(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 10;
    }
    return score % 47;
}

// Route 305: picks a trunk for the next call.
int pick_trunk_305(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 8;
    }
    return score % 52;
}

// Route 306: picks a trunk for the next call.
int pick_trunk_306(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 15;
    }
    return score % 37;
}

// Route 307: picks a trunk for the next call.
int pick_trunk_307(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 16;
    }
    return score % 59;
}

// Route 308: picks a trunk for the next call.
int pick_trunk_308(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 8;
    }
    return score % 41;
}

// Route 309: picks a trunk for the next call.
int pick_trunk_309(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 11;
    }
    return score % 25;
}

// Route 310: picks a trunk for the next call.
int pick_trunk_310(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 7;
    }
    return score % 23;
}

// Route 311: picks a trunk for the next call.
int pick_trunk_311(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 15;
    }
    return score % 21;
}

// Route 312: picks a trunk for the next call.
int pick_trunk_312(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 9;
    }
    return score % 59;
}

// Route 313: picks a trunk for the next call.
int pick_trunk_313(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 11;
    }
    return score % 35;
}

// Route 314: picks a trunk for the next call.
int pick_trunk_314(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 12;
    }
    return score % 61;
}

// Route 315: picks a trunk for the next call.
int pick_trunk_315(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 14;
    }
    return score % 20;
}

// Route 316: picks a trunk for the next call.
int pick_trunk_316(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 9;
    }
    return score % 56;
}

// Route 317: picks a trunk for the next call.
int pick_trunk_317(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 17;
    }
    return score % 44;
}

// Route 318: picks a trunk for the next call.
int pick_trunk_318(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 19;
    }
    return score % 35;
}

// Route 319: picks a trunk for the next call.
int pick_trunk_319(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 10;
    }
    return score % 27;
}

// Route 320: picks a trunk for the next call.
int pick_trunk_320(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 14;
    }
    return score % 61;
}

// Route 321: picks a trunk for the next call.
int pick_trunk_321(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 7;
    }
    return score % 33;
}

// Route 322: picks a trunk for the next call.
int pick_trunk_322(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 10;
    }
    return score % 54;
}

// Route 323: picks a trunk for the next call.
int pick_trunk_323(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 18;
    }
    return score % 38;
}

// Route 324: picks a trunk for the next call.
int pick_trunk_324(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 1;
    }
    return score % 50;
}

// Route 325: picks a trunk for the next call.
int pick_trunk_325(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 17;
    }
    return score % 44;
}

// Route 326: picks a trunk for the next call.
int pick_trunk_326(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 3;
    }
    return score % 16;
}

// Route 327: picks a trunk for the next call.
int pick_trunk_327(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 13;
    }
    return score % 15;
}

// Route 328: picks a trunk for the next call.
int pick_trunk_328(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 18;
    }
    return score % 16;
}

// Route 329: picks a trunk for the next call.
int pick_trunk_329(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 7;
    }
    return score % 37;
}

// Route 330: picks a trunk for the next call.
int pick_trunk_330(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 3;
    }
    return score % 20;
}

// Route 331: picks a trunk for the next call.
int pick_trunk_331(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 5;
    }
    return score % 40;
}

// Route 332: picks a trunk for the next call.
int pick_trunk_332(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 3;
    }
    return score % 13;
}

// Route 333: picks a trunk for the next call.
int pick_trunk_333(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 16;
    }
    return score % 18;
}

// Route 334: picks a trunk for the next call.
int pick_trunk_334(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 20;
    }
    return score % 25;
}

// Route 335: picks a trunk for the next call.
int pick_trunk_335(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 6;
    }
    return score % 57;
}

// Route 336: picks a trunk for the next call.
int pick_trunk_336(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 14;
    }
    return score % 57;
}

// Route 337: picks a trunk for the next call.
int pick_trunk_337(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 10;
    }
    return score % 8;
}

// Route 338: picks a trunk for the next call.
int pick_trunk_338(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 5;
    }
    return score % 19;
}

// Route 339: picks a trunk for the next call.
int pick_trunk_339(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 3;
    }
    return score % 41;
}

// Route 340: picks a trunk for the next call.
int pick_trunk_340(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 15;
    }
    return score % 63;
}

// Route 341: picks a trunk for the next call.
int pick_trunk_341(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 10;
    }
    return score % 55;
}

// Route 342: picks a trunk for the next call.
int pick_trunk_342(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 20;
    }
    return score % 62;
}

// Route 343: picks a trunk for the next call.
int pick_trunk_343(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 9;
    }
    return score % 60;
}

// Route 344: picks a trunk for the next call.
int pick_trunk_344(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 8;
    }
    return score % 62;
}

// Route 345: picks a trunk for the next call.
int pick_trunk_345(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 20;
    }
    return score % 20;
}

// Route 346: picks a trunk for the next call.
int pick_trunk_346(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 3;
    }
    return score % 24;
}

// Route 347: picks a trunk for the next call.
int pick_trunk_347(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 18;
    }
    return score % 15;
}

// Route 348: picks a trunk for the next call.
int pick_trunk_348(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 4;
    }
    return score % 24;
}

// Route 349: picks a trunk for the next call.
int pick_trunk_349(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 14;
    }
    return score % 15;
}

// Route 350: picks a trunk for the next call.
int pick_trunk_350(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 1;
    }
    return score % 58;
}

// Route 351: picks a trunk for the next call.
int pick_trunk_351(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 9;
    }
    return score % 46;
}

// Route 352: picks a trunk for the next call.
int pick_trunk_352(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 5;
    }
    return score % 18;
}

// Route 353: picks a trunk for the next call.
int pick_trunk_353(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 19;
    }
    return score % 52;
}

// Route 354: picks a trunk for the next call.
int pick_trunk_354(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 12;
    }
    return score % 26;
}

// Route 355: picks a trunk for the next call.
int pick_trunk_355(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 18;
    }
    return score % 12;
}

// Route 356: picks a trunk for the next call.
int pick_trunk_356(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 4;
    }
    return score % 19;
}

// Route 357: picks a trunk for the next call.
int pick_trunk_357(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 10;
    }
    return score % 35;
}

// Route 358: picks a trunk for the next call.
int pick_trunk_358(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 9;
    }
    return score % 15;
}

// Route 359: picks a trunk for the next call.
int pick_trunk_359(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 8;
    }
    return score % 17;
}

// Route 360: picks a trunk for the next call.
int pick_trunk_360(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 18;
    }
    return score % 49;
}

// Route 361: picks a trunk for the next call.
int pick_trunk_361(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 20;
    }
    return score % 17;
}

// Route 362: picks a trunk for the next call.
int pick_trunk_362(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 12;
    }
    return score % 38;
}

// Route 363: picks a trunk for the next call.
int pick_trunk_363(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 14;
    }
    return score % 28;
}

// Route 364: picks a trunk for the next call.
int pick_trunk_364(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 10;
    }
    return score % 49;
}

// Route 365: picks a trunk for the next call.
int pick_trunk_365(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 11;
    }
    return score % 20;
}

// Route 366: picks a trunk for the next call.
int pick_trunk_366(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 8;
    }
    return score % 52;
}

// Route 367: picks a trunk for the next call.
int pick_trunk_367(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 20;
    }
    return score % 59;
}

// Route 368: picks a trunk for the next call.
int pick_trunk_368(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 7;
    }
    return score % 21;
}

// Route 369: picks a trunk for the next call.
int pick_trunk_369(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 15;
    }
    return score % 16;
}

// Route 370: picks a trunk for the next call.
int pick_trunk_370(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 16;
    }
    return score % 37;
}

// Route 371: picks a trunk for the next call.
int pick_trunk_371(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 13;
    }
    return score % 22;
}

// Route 372: picks a trunk for the next call.
int pick_trunk_372(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 20;
    }
    return score % 42;
}

// Route 373: picks a trunk for the next call.
int pick_trunk_373(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 3;
    }
    return score % 45;
}

// Route 374: picks a trunk for the next call.
int pick_trunk_374(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 13;
    }
    return score % 30;
}

// Route 375: picks a trunk for the next call.
int pick_trunk_375(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 7;
    }
    return score % 22;
}

// Route 376: picks a trunk for the next call.
int pick_trunk_376(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 10;
    }
    return score % 64;
}

// Route 377: picks a trunk for the next call.
int pick_trunk_377(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 1;
    }
    return score % 33;
}

// Route 378: picks a trunk for the next call.
int pick_trunk_378(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 20;
    }
    return score % 11;
}

// Route 379: picks a trunk for the next call.
int pick_trunk_379(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 11;
    }
    return score % 23;
}

// Route 380: picks a trunk for the next call.
int pick_trunk_380(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 12;
    }
    return score % 46;
}

// Route 381: picks a trunk for the next call.
int pick_trunk_381(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 4;
    }
    return score % 45;
}

// Route 382: picks a trunk for the next call.
int pick_trunk_382(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 2;
    }
    return score % 26;
}

// Route 383: picks a trunk for the next call.
int pick_trunk_383(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 11;
    }
    return score % 31;
}

// Route 384: picks a trunk for the next call.
int pick_trunk_384(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 2;
    }
    return score % 63;
}

// Route 385: picks a trunk for the next call.
int pick_trunk_385(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 17;
    }
    return score % 17;
}

// Route 386: picks a trunk for the next call.
int pick_trunk_386(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 20;
    }
    return score % 20;
}

// Route 387: picks a trunk for the next call.
int pick_trunk_387(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 12;
    }
    return score % 46;
}

// Route 388: picks a trunk for the next call.
int pick_trunk_388(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 11;
    }
    return score % 40;
}

// Route 389: picks a trunk for the next call.
int pick_trunk_389(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 17;
    }
    return score % 27;
}

// Route 390: picks a trunk for the next call.
int pick_trunk_390(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 13;
    }
    return score % 24;
}

// Route 391: picks a trunk for the next call.
int pick_trunk_391(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 14;
    }
    return score % 60;
}

// Route 392: picks a trunk for the next call.
int pick_trunk_392(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 2;
    }
    return score % 38;
}

// Route 393: picks a trunk for the next call.
int pick_trunk_393(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 15;
    }
    return score % 16;
}

// Route 394: picks a trunk for the next call.
int pick_trunk_394(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 4;
    }
    return score % 29;
}

// Route 395: picks a trunk for the next call.
int pick_trunk_395(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 3;
    }
    return score % 43;
}

// Route 396: picks a trunk for the next call.
int pick_trunk_396(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 1;
    }
    return score % 57;
}

// Route 397: picks a trunk for the next call.
int pick_trunk_397(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 14;
    }
    return score % 27;
}

// Route 398: picks a trunk for the next call.
int pick_trunk_398(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 7;
    }
    return score % 9;
}

// Route 399: picks a trunk for the next call.
int pick_trunk_399(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 10;
    }
    return score % 37;
}

// Route 400: picks a trunk for the next call.
int pick_trunk_400(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 8;
    }
    return score % 57;
}

// Route 401: picks a trunk for the next call.
int pick_trunk_401(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 6;
    }
    return score % 13;
}

// Route 402: picks a trunk for the next call.
int pick_trunk_402(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 11;
    }
    return score % 32;
}

// Route 403: picks a trunk for the next call.
int pick_trunk_403(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 8;
    }
    return score % 8;
}

// Route 404: picks a trunk for the next call.
int pick_trunk_404(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 14;
    }
    return score % 50;
}

// Route 405: picks a trunk for the next call.
int pick_trunk_405(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 8;
    }
    return score % 40;
}

// Route 406: picks a trunk for the next call.
int pick_trunk_406(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 2;
    }
    return score % 43;
}

// Route 407: picks a trunk for the next call.
int pick_trunk_407(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 1;
    }
    return score % 34;
}

// Route 408: picks a trunk for the next call.
int pick_trunk_408(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 13;
    }
    return score % 9;
}

// Route 409: picks a trunk for the next call.
int pick_trunk_409(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 5;
    }
    return score % 38;
}

// Route 410: picks a trunk for the next call.
int pick_trunk_410(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 9;
    }
    return score % 22;
}

// Route 411: picks a trunk for the next call.
int pick_trunk_411(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 14;
    }
    return score % 8;
}

// Route 412: picks a trunk for the next call.
int pick_trunk_412(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 4;
    }
    return score % 58;
}

// Route 413: picks a trunk for the next call.
int pick_trunk_413(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 8;
    }
    return score % 30;
}

// Route 414: picks a trunk for the next call.
int pick_trunk_414(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 18;
    }
    return score % 36;
}

// Route 415: picks a trunk for the next call.
int pick_trunk_415(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 13;
    }
    return score % 33;
}

// Route 416: picks a trunk for the next call.
int pick_trunk_416(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 11;
    }
    return score % 39;
}

// Route 417: picks a trunk for the next call.
int pick_trunk_417(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 16;
    }
    return score % 54;
}

// Route 418: picks a trunk for the next call.
int pick_trunk_418(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 15;
    }
    return score % 17;
}

// Route 419: picks a trunk for the next call.
int pick_trunk_419(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 5;
    }
    return score % 38;
}

// Route 420: picks a trunk for the next call.
int pick_trunk_420(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 15;
    }
    return score % 13;
}

// Route 421: picks a trunk for the next call.
int pick_trunk_421(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 1;
    }
    return score % 48;
}

// Route 422: picks a trunk for the next call.
int pick_trunk_422(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 19;
    }
    return score % 64;
}

// Route 423: picks a trunk for the next call.
int pick_trunk_423(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 6;
    }
    return score % 43;
}

// Route 424: picks a trunk for the next call.
int pick_trunk_424(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 11;
    }
    return score % 30;
}

// Route 425: picks a trunk for the next call.
int pick_trunk_425(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 1;
    }
    return score % 44;
}

// Route 426: picks a trunk for the next call.
int pick_trunk_426(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 10;
    }
    return score % 26;
}

// Route 427: picks a trunk for the next call.
int pick_trunk_427(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 11;
    }
    return score % 30;
}

// Route 428: picks a trunk for the next call.
int pick_trunk_428(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 10;
    }
    return score % 27;
}

// Route 429: picks a trunk for the next call.
int pick_trunk_429(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 20;
    }
    return score % 33;
}

// Route 430: picks a trunk for the next call.
int pick_trunk_430(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 17;
    }
    return score % 49;
}

// Route 431: picks a trunk for the next call.
int pick_trunk_431(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 12;
    }
    return score % 19;
}

// Route 432: picks a trunk for the next call.
int pick_trunk_432(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 2;
    }
    return score % 14;
}

// Route 433: picks a trunk for the next call.
int pick_trunk_433(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 16;
    }
    return score % 50;
}

// Route 434: picks a trunk for the next call.
int pick_trunk_434(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 3;
    }
    return score % 39;
}

// Route 435: picks a trunk for the next call.
int pick_trunk_435(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 4;
    }
    return score % 58;
}

// Route 436: picks a trunk for the next call.
int pick_trunk_436(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 12;
    }
    return score % 31;
}

// Route 437: picks a trunk for the next call.
int pick_trunk_437(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 1;
    }
    return score % 17;
}

// Route 438: picks a trunk for the next call.
int pick_trunk_438(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 4;
    }
    return score % 35;
}

// Route 439: picks a trunk for the next call.
int pick_trunk_439(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 15;
    }
    return score % 10;
}

// Route 440: picks a trunk for the next call.
int pick_trunk_440(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 17;
    }
    return score % 26;
}

// Route 441: picks a trunk for the next call.
int pick_trunk_441(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 3;
    }
    return score % 61;
}

// Route 442: picks a trunk for the next call.
int pick_trunk_442(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 18;
    }
    return score % 50;
}

// Route 443: picks a trunk for the next call.
int pick_trunk_443(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 12;
    }
    return score % 32;
}

// Route 444: picks a trunk for the next call.
int pick_trunk_444(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 13;
    }
    return score % 60;
}

// Route 445: picks a trunk for the next call.
int pick_trunk_445(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 3;
    }
    return score % 21;
}

// Route 446: picks a trunk for the next call.
int pick_trunk_446(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 14;
    }
    return score % 42;
}

// Route 447: picks a trunk for the next call.
int pick_trunk_447(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 11;
    }
    return score % 30;
}

// Route 448: picks a trunk for the next call.
int pick_trunk_448(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 15;
    }
    return score % 18;
}

// Route 449: picks a trunk for the next call.
int pick_trunk_449(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 3;
    }
    return score % 28;
}

// Route 450: picks a trunk for the next call.
int pick_trunk_450(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 19;
    }
    return score % 18;
}

// Route 451: picks a trunk for the next call.
int pick_trunk_451(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 9;
    }
    return score % 58;
}

// Route 452: picks a trunk for the next call.
int pick_trunk_452(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 17;
    }
    return score % 8;
}

// Route 453: picks a trunk for the next call.
int pick_trunk_453(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 11;
    }
    return score % 8;
}

// Route 454: picks a trunk for the next call.
int pick_trunk_454(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 11;
    }
    return score % 37;
}

// Route 455: picks a trunk for the next call.
int pick_trunk_455(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 14;
    }
    return score % 60;
}

// Route 456: picks a trunk for the next call.
int pick_trunk_456(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 6;
    }
    return score % 24;
}

// Route 457: picks a trunk for the next call.
int pick_trunk_457(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 11;
    }
    return score % 60;
}

// Route 458: picks a trunk for the next call.
int pick_trunk_458(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 2;
    }
    return score % 37;
}

// Route 459: picks a trunk for the next call.
int pick_trunk_459(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 13;
    }
    return score % 63;
}

// Route 460: picks a trunk for the next call.
int pick_trunk_460(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 18;
    }
    return score % 38;
}

// Route 461: picks a trunk for the next call.
int pick_trunk_461(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 8;
    }
    return score % 23;
}

// Route 462: picks a trunk for the next call.
int pick_trunk_462(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 17;
    }
    return score % 14;
}

// Route 463: picks a trunk for the next call.
int pick_trunk_463(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 3;
    }
    return score % 38;
}

// Route 464: picks a trunk for the next call.
int pick_trunk_464(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 6;
    }
    return score % 34;
}

// Route 465: picks a trunk for the next call.
int pick_trunk_465(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 2;
    }
    return score % 11;
}

// Route 466: picks a trunk for the next call.
int pick_trunk_466(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 5;
    }
    return score % 27;
}

// Route 467: picks a trunk for the next call.
int pick_trunk_467(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 5;
    }
    return score % 30;
}

// Route 468: picks a trunk for the next call.
int pick_trunk_468(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 12;
    }
    return score % 17;
}

// Route 469: picks a trunk for the next call.
int pick_trunk_469(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 6;
    }
    return score % 59;
}

// Route 470: picks a trunk for the next call.
int pick_trunk_470(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 13;
    }
    return score % 32;
}

// Route 471: picks a trunk for the next call.
int pick_trunk_471(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 14;
    }
    return score % 63;
}

// Route 472: picks a trunk for the next call.
int pick_trunk_472(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 10;
    }
    return score % 63;
}

// Route 473: picks a trunk for the next call.
int pick_trunk_473(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 2;
    }
    return score % 18;
}

// Route 474: picks a trunk for the next call.
int pick_trunk_474(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 15;
    }
    return score % 53;
}

// Route 475: picks a trunk for the next call.
int pick_trunk_475(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 14;
    }
    return score % 39;
}

// Route 476: picks a trunk for the next call.
int pick_trunk_476(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 9;
    }
    return score % 48;
}

// Route 477: picks a trunk for the next call.
int pick_trunk_477(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 9;
    }
    return score % 11;
}

// Route 478: picks a trunk for the next call.
int pick_trunk_478(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 16;
    }
    return score % 54;
}

// Route 479: picks a trunk for the next call.
int pick_trunk_479(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 4;
    }
    return score % 25;
}

// Route 480: picks a trunk for the next call.
int pick_trunk_480(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 5;
    }
    return score % 54;
}

// Route 481: picks a trunk for the next call.
int pick_trunk_481(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 19;
    }
    return score % 31;
}

// Route 482: picks a trunk for the next call.
int pick_trunk_482(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 5;
    }
    return score % 46;
}

// Route 483: picks a trunk for the next call.
int pick_trunk_483(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 16;
    }
    return score % 51;
}

// Route 484: picks a trunk for the next call.
int pick_trunk_484(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 20;
    }
    return score % 15;
}

// Route 485: picks a trunk for the next call.
int pick_trunk_485(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 4;
    }
    return score % 28;
}

// Route 486: picks a trunk for the next call.
int pick_trunk_486(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 14;
    }
    return score % 64;
}

// Route 487: picks a trunk for the next call.
int pick_trunk_487(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 2;
    }
    return score % 17;
}

// Route 488: picks a trunk for the next call.
int pick_trunk_488(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 4;
    }
    return score % 59;
}

// Route 489: picks a trunk for the next call.
int pick_trunk_489(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 19;
    }
    return score % 44;
}

// Route 490: picks a trunk for the next call.
int pick_trunk_490(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 16;
    }
    return score % 22;
}

// Route 491: picks a trunk for the next call.
int pick_trunk_491(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 8;
    }
    return score % 63;
}

// Route 492: picks a trunk for the next call.
int pick_trunk_492(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 17;
    }
    return score % 25;
}

// Route 493: picks a trunk for the next call.
int pick_trunk_493(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 17;
    }
    return score % 18;
}

// Route 494: picks a trunk for the next call.
int pick_trunk_494(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 3;
    }
    return score % 35;
}

// Route 495: picks a trunk for the next call.
int pick_trunk_495(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 5;
    }
    return score % 19;
}

// Route 496: picks a trunk for the next call.
int pick_trunk_496(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 11;
    }
    return score % 18;
}

// Route 497: picks a trunk for the next call.
int pick_trunk_497(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 4;
    }
    return score % 19;
}

// Route 498: picks a trunk for the next call.
int pick_trunk_498(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 10;
    }
    return score % 42;
}

// Route 499: picks a trunk for the next call.
int pick_trunk_499(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 14;
    }
    return score % 23;
}

// Route 500: picks a trunk for the next call.
int pick_trunk_500(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 18;
    }
    return score % 53;
}

// Route 501: picks a trunk for the next call.
int pick_trunk_501(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 16;
    }
    return score % 46;
}

// Route 502: picks a trunk for the next call.
int pick_trunk_502(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 9;
    }
    return score % 26;
}

// Route 503: picks a trunk for the next call.
int pick_trunk_503(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 20;
    }
    return score % 60;
}

// Route 504: picks a trunk for the next call.
int pick_trunk_504(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 17;
    }
    return score % 57;
}

// Route 505: picks a trunk for the next call.
int pick_trunk_505(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 2;
    }
    return score % 59;
}

// Route 506: picks a trunk for the next call.
int pick_trunk_506(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 15;
    }
    return score % 41;
}

// Route 507: picks a trunk for the next call.
int pick_trunk_507(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 4;
    }
    return score % 51;
}

// Route 508: picks a trunk for the next call.
int pick_trunk_508(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 16;
    }
    return score % 39;
}

// Route 509: picks a trunk for the next call.
int pick_trunk_509(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 16;
    }
    return score % 23;
}

// Route 510: picks a trunk for the next call.
int pick_trunk_510(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 7;
    }
    return score % 27;
}

// Route 511: picks a trunk for the next call.
int pick_trunk_511(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 5;
    }
    return score % 22;
}

// Route 512: picks a trunk for the next call.
int pick_trunk_512(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 10;
    }
    return score % 23;
}

// Route 513: picks a trunk for the next call.
int pick_trunk_513(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 6;
    }
    return score % 38;
}

// Route 514: picks a trunk for the next call.
int pick_trunk_514(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 19;
    }
    return score % 24;
}

// Route 515: picks a trunk for the next call.
int pick_trunk_515(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 8;
    }
    return score % 23;
}

// Route 516: picks a trunk for the next call.
int pick_trunk_516(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 14;
    }
    return score % 55;
}

// Route 517: picks a trunk for the next call.
int pick_trunk_517(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 2;
    }
    return score % 58;
}

// Route 518: picks a trunk for the next call.
int pick_trunk_518(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 12;
    }
    return score % 60;
}

// Route 519: picks a trunk for the next call.
int pick_trunk_519(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 17;
    }
    return score % 17;
}

// Route 520: picks a trunk for the next call.
int pick_trunk_520(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 9;
    }
    return score % 45;
}

// Route 521: picks a trunk for the next call.
int pick_trunk_521(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 14;
    }
    return score % 24;
}

// Route 522: picks a trunk for the next call.
int pick_trunk_522(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 18;
    }
    return score % 38;
}

// Route 523: picks a trunk for the next call.
int pick_trunk_523(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 10;
    }
    return score % 49;
}

// Route 524: picks a trunk for the next call.
int pick_trunk_524(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 18;
    }
    return score % 12;
}

// Route 525: picks a trunk for the next call.
int pick_trunk_525(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 1;
    }
    return score % 52;
}

// Route 526: picks a trunk for the next call.
int pick_trunk_526(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 19;
    }
    return score % 9;
}

// Route 527: picks a trunk for the next call.
int pick_trunk_527(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 9;
    }
    return score % 12;
}

// Route 528: picks a trunk for the next call.
int pick_trunk_528(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 14;
    }
    return score % 27;
}

// Route 529: picks a trunk for the next call.
int pick_trunk_529(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 9;
    }
    return score % 14;
}

// Route 530: picks a trunk for the next call.
int pick_trunk_530(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 13;
    }
    return score % 13;
}

// Route 531: picks a trunk for the next call.
int pick_trunk_531(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 1;
    }
    return score % 29;
}

// Route 532: picks a trunk for the next call.
int pick_trunk_532(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 10;
    }
    return score % 23;
}

// Route 533: picks a trunk for the next call.
int pick_trunk_533(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 1;
    }
    return score % 19;
}

// Route 534: picks a trunk for the next call.
int pick_trunk_534(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 14;
    }
    return score % 13;
}

// Route 535: picks a trunk for the next call.
int pick_trunk_535(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 11;
    }
    return score % 33;
}

// Route 536: picks a trunk for the next call.
int pick_trunk_536(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 2;
    }
    return score % 39;
}

// Route 537: picks a trunk for the next call.
int pick_trunk_537(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 2;
    }
    return score % 20;
}

// Route 538: picks a trunk for the next call.
int pick_trunk_538(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 19;
    }
    return score % 58;
}

// Route 539: picks a trunk for the next call.
int pick_trunk_539(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 5;
    }
    return score % 62;
}

// Route 540: picks a trunk for the next call.
int pick_trunk_540(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 20;
    }
    return score % 48;
}

// Route 541: picks a trunk for the next call.
int pick_trunk_541(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 19;
    }
    return score % 42;
}

// Route 542: picks a trunk for the next call.
int pick_trunk_542(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 16;
    }
    return score % 64;
}

// Route 543: picks a trunk for the next call.
int pick_trunk_543(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 20;
    }
    return score % 9;
}

// Route 544: picks a trunk for the next call.
int pick_trunk_544(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 19;
    }
    return score % 51;
}

// Route 545: picks a trunk for the next call.
int pick_trunk_545(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 20;
    }
    return score % 14;
}

// Route 546: picks a trunk for the next call.
int pick_trunk_546(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 19;
    }
    return score % 17;
}

// Route 547: picks a trunk for the next call.
int pick_trunk_547(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 17;
    }
    return score % 41;
}

// Route 548: picks a trunk for the next call.
int pick_trunk_548(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 16;
    }
    return score % 29;
}

// Route 549: picks a trunk for the next call.
int pick_trunk_549(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 17;
    }
    return score % 14;
}

// Route 550: picks a trunk for the next call.
int pick_trunk_550(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 7;
    }
    return score % 47;
}

// Route 551: picks a trunk for the next call.
int pick_trunk_551(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 18;
    }
    return score % 9;
}

// Route 552: picks a trunk for the next call.
int pick_trunk_552(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 16;
    }
    return score % 15;
}

// Route 553: picks a trunk for the next call.
int pick_trunk_553(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 8;
    }
    return score % 29;
}

// Route 554: picks a trunk for the next call.
int pick_trunk_554(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 14;
    }
    return score % 24;
}

// Route 555: picks a trunk for the next call.
int pick_trunk_555(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 15;
    }
    return score % 35;
}

// Route 556: picks a trunk for the next call.
int pick_trunk_556(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 4;
    }
    return score % 55;
}

// Route 557: picks a trunk for the next call.
int pick_trunk_557(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 3;
    }
    return score % 46;
}

// Route 558: picks a trunk for the next call.
int pick_trunk_558(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 3;
    }
    return score % 14;
}

// Route 559: picks a trunk for the next call.
int pick_trunk_559(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 5;
    }
    return score % 33;
}

// Route 560: picks a trunk for the next call.
int pick_trunk_560(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 14;
    }
    return score % 51;
}

// Route 561: picks a trunk for the next call.
int pick_trunk_561(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 17;
    }
    return score % 48;
}

// Route 562: picks a trunk for the next call.
int pick_trunk_562(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 5;
    }
    return score % 54;
}

// Route 563: picks a trunk for the next call.
int pick_trunk_563(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 14;
    }
    return score % 21;
}

// Route 564: picks a trunk for the next call.
int pick_trunk_564(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 19;
    }
    return score % 23;
}

// Route 565: picks a trunk for the next call.
int pick_trunk_565(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 20;
    }
    return score % 29;
}

// Route 566: picks a trunk for the next call.
int pick_trunk_566(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 19;
    }
    return score % 33;
}

// Route 567: picks a trunk for the next call.
int pick_trunk_567(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 17;
    }
    return score % 46;
}

// Route 568: picks a trunk for the next call.
int pick_trunk_568(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 8;
    }
    return score % 33;
}

// Route 569: picks a trunk for the next call.
int pick_trunk_569(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 13;
    }
    return score % 58;
}

// Route 570: picks a trunk for the next call.
int pick_trunk_570(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 17;
    }
    return score % 23;
}

// Route 571: picks a trunk for the next call.
int pick_trunk_571(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 11;
    }
    return score % 30;
}

// Route 572: picks a trunk for the next call.
int pick_trunk_572(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 9;
    }
    return score % 62;
}

// Route 573: picks a trunk for the next call.
int pick_trunk_573(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 3;
    }
    return score % 31;
}

// Route 574: picks a trunk for the next call.
int pick_trunk_574(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 14;
    }
    return score % 53;
}

// Route 575: picks a trunk for the next call.
int pick_trunk_575(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 8;
    }
    return score % 17;
}

// Route 576: picks a trunk for the next call.
int pick_trunk_576(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 12;
    }
    return score % 29;
}

// Route 577: picks a trunk for the next call.
int pick_trunk_577(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 16;
    }
    return score % 22;
}

// Route 578: picks a trunk for the next call.
int pick_trunk_578(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 15;
    }
    return score % 20;
}

// Route 579: picks a trunk for the next call.
int pick_trunk_579(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 7;
    }
    return score % 11;
}

// Route 580: picks a trunk for the next call.
int pick_trunk_580(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 14;
    }
    return score % 17;
}

// Route 581: picks a trunk for the next call.
int pick_trunk_581(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 4;
    }
    return score % 25;
}

// Route 582: picks a trunk for the next call.
int pick_trunk_582(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 18;
    }
    return score % 37;
}

// Route 583: picks a trunk for the next call.
int pick_trunk_583(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 6;
    }
    return score % 21;
}

// Route 584: picks a trunk for the next call.
int pick_trunk_584(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 19;
    }
    return score % 57;
}

// Route 585: picks a trunk for the next call.
int pick_trunk_585(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 5;
    }
    return score % 54;
}

// Route 586: picks a trunk for the next call.
int pick_trunk_586(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 18;
    }
    return score % 52;
}

// Route 587: picks a trunk for the next call.
int pick_trunk_587(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 12;
    }
    return score % 31;
}

// Route 588: picks a trunk for the next call.
int pick_trunk_588(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 8;
    }
    return score % 33;
}

// Route 589: picks a trunk for the next call.
int pick_trunk_589(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 11;
    }
    return score % 9;
}

// Route 590: picks a trunk for the next call.
int pick_trunk_590(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 1;
    }
    return score % 59;
}

// Route 591: picks a trunk for the next call.
int pick_trunk_591(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 14;
    }
    return score % 12;
}

// Route 592: picks a trunk for the next call.
int pick_trunk_592(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 14;
    }
    return score % 16;
}

// Route 593: picks a trunk for the next call.
int pick_trunk_593(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 18;
    }
    return score % 22;
}

// Route 594: picks a trunk for the next call.
int pick_trunk_594(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 11;
    }
    return score % 30;
}

// Route 595: picks a trunk for the next call.
int pick_trunk_595(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 17;
    }
    return score % 49;
}

// Route 596: picks a trunk for the next call.
int pick_trunk_596(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 15;
    }
    return score % 34;
}

// Route 597: picks a trunk for the next call.
int pick_trunk_597(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 19;
    }
    return score % 54;
}

// Route 598: picks a trunk for the next call.
int pick_trunk_598(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 3;
    }
    return score % 24;
}

// Route 599: picks a trunk for the next call.
int pick_trunk_599(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 15;
    }
    return score % 12;
}

// Route 600: picks a trunk for the next call.
int pick_trunk_600(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 14;
    }
    return score % 9;
}

// Route 601: picks a trunk for the next call.
int pick_trunk_601(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 16;
    }
    return score % 23;
}

// Route 602: picks a trunk for the next call.
int pick_trunk_602(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 6;
    }
    return score % 58;
}

// Route 603: picks a trunk for the next call.
int pick_trunk_603(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 13;
    }
    return score % 63;
}

// Route 604: picks a trunk for the next call.
int pick_trunk_604(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 10;
    }
    return score % 27;
}

// Route 605: picks a trunk for the next call.
int pick_trunk_605(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 1;
    }
    return score % 57;
}

// Route 606: picks a trunk for the next call.
int pick_trunk_606(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 10;
    }
    return score % 27;
}

// Route 607: picks a trunk for the next call.
int pick_trunk_607(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 14;
    }
    return score % 10;
}

// Route 608: picks a trunk for the next call.
int pick_trunk_608(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 19;
    }
    return score % 48;
}

// Route 609: picks a trunk for the next call.
int pick_trunk_609(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 7;
    }
    return score % 48;
}

// Route 610: picks a trunk for the next call.
int pick_trunk_610(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 8;
    }
    return score % 28;
}

// Route 611: picks a trunk for the next call.
int pick_trunk_611(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 8;
    }
    return score % 9;
}

// Route 612: picks a trunk for the next call.
int pick_trunk_612(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 4;
    }
    return score % 22;
}

// Route 613: picks a trunk for the next call.
int pick_trunk_613(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 6;
    }
    return score % 8;
}

// Route 614: picks a trunk for the next call.
int pick_trunk_614(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 10;
    }
    return score % 13;
}

// Route 615: picks a trunk for the next call.
int pick_trunk_615(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 17;
    }
    return score % 32;
}

// Route 616: picks a trunk for the next call.
int pick_trunk_616(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 9;
    }
    return score % 15;
}

// Route 617: picks a trunk for the next call.
int pick_trunk_617(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 15;
    }
    return score % 53;
}

// Route 618: picks a trunk for the next call.
int pick_trunk_618(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 16;
    }
    return score % 24;
}

// Route 619: picks a trunk for the next call.
int pick_trunk_619(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 17;
    }
    return score % 59;
}

// Route 620: picks a trunk for the next call.
int pick_trunk_620(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 20;
    }
    return score % 29;
}

// Route 621: picks a trunk for the next call.
int pick_trunk_621(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 19;
    }
    return score % 31;
}

// Route 622: picks a trunk for the next call.
int pick_trunk_622(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 14;
    }
    return score % 24;
}

// Route 623: picks a trunk for the next call.
int pick_trunk_623(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 14;
    }
    return score % 32;
}

// Route 624: picks a trunk for the next call.
int pick_trunk_624(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 18;
    }
    return score % 61;
}

// Route 625: picks a trunk for the next call.
int pick_trunk_625(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 9;
    }
    return score % 48;
}

// Route 626: picks a trunk for the next call.
int pick_trunk_626(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 11;
    }
    return score % 29;
}

// Route 627: picks a trunk for the next call.
int pick_trunk_627(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 11;
    }
    return score % 14;
}

// Route 628: picks a trunk for the next call.
int pick_trunk_628(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 10;
    }
    return score % 53;
}

// Route 629: picks a trunk for the next call.
int pick_trunk_629(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 8;
    }
    return score % 58;
}

// Route 630: picks a trunk for the next call.
int pick_trunk_630(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 11;
    }
    return score % 36;
}

// Route 631: picks a trunk for the next call.
int pick_trunk_631(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 12;
    }
    return score % 44;
}

// Route 632: picks a trunk for the next call.
int pick_trunk_632(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 1;
    }
    return score % 49;
}

// Route 633: picks a trunk for the next call.
int pick_trunk_633(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 15;
    }
    return score % 53;
}

// Route 634: picks a trunk for the next call.
int pick_trunk_634(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 4;
    }
    return score % 52;
}

// Route 635: picks a trunk for the next call.
int pick_trunk_635(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 14;
    }
    return score % 52;
}

// Route 636: picks a trunk for the next call.
int pick_trunk_636(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 13;
    }
    return score % 15;
}

// Route 637: picks a trunk for the next call.
int pick_trunk_637(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 17;
    }
    return score % 60;
}

// Route 638: picks a trunk for the next call.
int pick_trunk_638(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 13;
    }
    return score % 43;
}

// Route 639: picks a trunk for the next call.
int pick_trunk_639(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 11;
    }
    return score % 64;
}

// Route 640: picks a trunk for the next call.
int pick_trunk_640(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 19;
    }
    return score % 12;
}

// Route 641: picks a trunk for the next call.
int pick_trunk_641(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 2;
    }
    return score % 40;
}

// Route 642: picks a trunk for the next call.
int pick_trunk_642(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 8;
    }
    return score % 60;
}

// Route 643: picks a trunk for the next call.
int pick_trunk_643(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 20;
    }
    return score % 30;
}

// Route 644: picks a trunk for the next call.
int pick_trunk_644(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 11;
    }
    return score % 54;
}

// Route 645: picks a trunk for the next call.
int pick_trunk_645(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 10;
    }
    return score % 19;
}

// Route 646: picks a trunk for the next call.
int pick_trunk_646(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 14;
    }
    return score % 44;
}

// Route 647: picks a trunk for the next call.
int pick_trunk_647(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 2;
    }
    return score % 29;
}

// Route 648: picks a trunk for the next call.
int pick_trunk_648(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 17;
    }
    return score % 11;
}

// Route 649: picks a trunk for the next call.
int pick_trunk_649(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 12;
    }
    return score % 8;
}

// Route 650: picks a trunk for the next call.
int pick_trunk_650(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 17;
    }
    return score % 17;
}

// Route 651: picks a trunk for the next call.
int pick_trunk_651(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 3;
    }
    return score % 15;
}

// Route 652: picks a trunk for the next call.
int pick_trunk_652(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 3;
    }
    return score % 8;
}

// Route 653: picks a trunk for the next call.
int pick_trunk_653(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 5;
    }
    return score % 31;
}

// Route 654: picks a trunk for the next call.
int pick_trunk_654(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 12;
    }
    return score % 10;
}

// Route 655: picks a trunk for the next call.
int pick_trunk_655(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 19;
    }
    return score % 31;
}

// Route 656: picks a trunk for the next call.
int pick_trunk_656(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 2;
    }
    return score % 38;
}

// Route 657: picks a trunk for the next call.
int pick_trunk_657(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 3;
    }
    return score % 40;
}

// Route 658: picks a trunk for the next call.
int pick_trunk_658(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 10;
    }
    return score % 57;
}

// Route 659: picks a trunk for the next call.
int pick_trunk_659(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 11;
    }
    return score % 23;
}

// Route 660: picks a trunk for the next call.
int pick_trunk_660(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 19;
    }
    return score % 48;
}

// Route 661: picks a trunk for the next call.
int pick_trunk_661(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 8;
    }
    return score % 26;
}

// Route 662: picks a trunk for the next call.
int pick_trunk_662(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 5;
    }
    return score % 12;
}

// Route 663: picks a trunk for the next call.
int pick_trunk_663(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 10;
    }
    return score % 56;
}

// Route 664: picks a trunk for the next call.
int pick_trunk_664(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 2;
    }
    return score % 22;
}

// Route 665: picks a trunk for the next call.
int pick_trunk_665(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 8;
    }
    return score % 18;
}

// Route 666: picks a trunk for the next call.
int pick_trunk_666(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 11;
    }
    return score % 12;
}

// Route 667: picks a trunk for the next call.
int pick_trunk_667(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 5;
    }
    return score % 37;
}

// Route 668: picks a trunk for the next call.
int pick_trunk_668(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 8;
    }
    return score % 28;
}

// Route 669: picks a trunk for the next call.
int pick_trunk_669(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 7;
    }
    return score % 17;
}

// Route 670: picks a trunk for the next call.
int pick_trunk_670(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 15;
    }
    return score % 62;
}

// Route 671: picks a trunk for the next call.
int pick_trunk_671(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 17;
    }
    return score % 61;
}

// Route 672: picks a trunk for the next call.
int pick_trunk_672(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 1;
    }
    return score % 53;
}

// Route 673: picks a trunk for the next call.
int pick_trunk_673(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 5;
    }
    return score % 33;
}

// Route 674: picks a trunk for the next call.
int pick_trunk_674(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 8;
    }
    return score % 46;
}

// Route 675: picks a trunk for the next call.
int pick_trunk_675(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 14;
    }
    return score % 63;
}

// Route 676: picks a trunk for the next call.
int pick_trunk_676(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 15;
    }
    return score % 64;
}

// Route 677: picks a trunk for the next call.
int pick_trunk_677(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 6;
    }
    return score % 41;
}

// Route 678: picks a trunk for the next call.
int pick_trunk_678(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 8;
    }
    return score % 26;
}

// Route 679: picks a trunk for the next call.
int pick_trunk_679(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 7;
    }
    return score % 63;
}

// Route 680: picks a trunk for the next call.
int pick_trunk_680(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 15;
    }
    return score % 59;
}

// Route 681: picks a trunk for the next call.
int pick_trunk_681(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 11;
    }
    return score % 47;
}

// Route 682: picks a trunk for the next call.
int pick_trunk_682(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 1;
    }
    return score % 19;
}

// Route 683: picks a trunk for the next call.
int pick_trunk_683(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 16;
    }
    return score % 16;
}

// Route 684: picks a trunk for the next call.
int pick_trunk_684(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 7;
    }
    return score % 33;
}

// Route 685: picks a trunk for the next call.
int pick_trunk_685(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 17;
    }
    return score % 43;
}

// Route 686: picks a trunk for the next call.
int pick_trunk_686(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 6;
    }
    return score % 56;
}

// Route 687: picks a trunk for the next call.
int pick_trunk_687(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 1;
    }
    return score % 60;
}

// Route 688: picks a trunk for the next call.
int pick_trunk_688(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 2;
    }
    return score % 39;
}

// Route 689: picks a trunk for the next call.
int pick_trunk_689(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 11;
    }
    return score % 59;
}

// Route 690: picks a trunk for the next call.
int pick_trunk_690(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 13;
    }
    return score % 22;
}

// Route 691: picks a trunk for the next call.
int pick_trunk_691(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 16;
    }
    return score % 10;
}

// Route 692: picks a trunk for the next call.
int pick_trunk_692(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 7;
    }
    return score % 33;
}

// Route 693: picks a trunk for the next call.
int pick_trunk_693(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 1;
    }
    return score % 8;
}

// Route 694: picks a trunk for the next call.
int pick_trunk_694(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 9;
    }
    return score % 44;
}

// Route 695: picks a trunk for the next call.
int pick_trunk_695(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 5;
    }
    return score % 60;
}

// Route 696: picks a trunk for the next call.
int pick_trunk_696(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 17;
    }
    return score % 47;
}

// Route 697: picks a trunk for the next call.
int pick_trunk_697(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 5;
    }
    return score % 41;
}

// Route 698: picks a trunk for the next call.
int pick_trunk_698(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 18;
    }
    return score % 55;
}

// Route 699: picks a trunk for the next call.
int pick_trunk_699(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 18;
    }
    return score % 35;
}

// Route 700: picks a trunk for the next call.
int pick_trunk_700(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 17;
    }
    return score % 56;
}

// Route 701: picks a trunk for the next call.
int pick_trunk_701(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 8;
    }
    return score % 24;
}

// Route 702: picks a trunk for the next call.
int pick_trunk_702(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 20;
    }
    return score % 28;
}

// Route 703: picks a trunk for the next call.
int pick_trunk_703(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 1;
    }
    return score % 63;
}

// Route 704: picks a trunk for the next call.
int pick_trunk_704(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 5;
    }
    return score % 26;
}

// Route 705: picks a trunk for the next call.
int pick_trunk_705(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 11;
    }
    return score % 56;
}

// Route 706: picks a trunk for the next call.
int pick_trunk_706(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 8;
    }
    return score % 46;
}

// Route 707: picks a trunk for the next call.
int pick_trunk_707(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 19;
    }
    return score % 21;
}

// Route 708: picks a trunk for the next call.
int pick_trunk_708(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 14;
    }
    return score % 53;
}

// Route 709: picks a trunk for the next call.
int pick_trunk_709(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 17;
    }
    return score % 60;
}

// Route 710: picks a trunk for the next call.
int pick_trunk_710(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 6;
    }
    return score % 31;
}

// Route 711: picks a trunk for the next call.
int pick_trunk_711(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 6;
    }
    return score % 19;
}

// Route 712: picks a trunk for the next call.
int pick_trunk_712(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 14;
    }
    return score % 50;
}

// Route 713: picks a trunk for the next call.
int pick_trunk_713(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 14;
    }
    return score % 34;
}

// Route 714: picks a trunk for the next call.
int pick_trunk_714(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 9;
    }
    return score % 32;
}

// Route 715: picks a trunk for the next call.
int pick_trunk_715(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 16;
    }
    return score % 51;
}

// Route 716: picks a trunk for the next call.
int pick_trunk_716(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 9;
    }
    return score % 51;
}

// Route 717: picks a trunk for the next call.
int pick_trunk_717(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 8;
    }
    return score % 29;
}

// Route 718: picks a trunk for the next call.
int pick_trunk_718(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 3;
    }
    return score % 44;
}

// Route 719: picks a trunk for the next call.
int pick_trunk_719(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 1;
    }
    return score % 62;
}

// Route 720: picks a trunk for the next call.
int pick_trunk_720(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 16;
    }
    return score % 53;
}

// Route 721: picks a trunk for the next call.
int pick_trunk_721(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 12;
    }
    return score % 39;
}

// Route 722: picks a trunk for the next call.
int pick_trunk_722(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 10;
    }
    return score % 64;
}

// Route 723: picks a trunk for the next call.
int pick_trunk_723(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 7;
    }
    return score % 53;
}

// Route 724: picks a trunk for the next call.
int pick_trunk_724(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 19;
    }
    return score % 60;
}

// Route 725: picks a trunk for the next call.
int pick_trunk_725(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 5;
    }
    return score % 62;
}

// Route 726: picks a trunk for the next call.
int pick_trunk_726(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 12;
    }
    return score % 37;
}

// Route 727: picks a trunk for the next call.
int pick_trunk_727(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 18;
    }
    return score % 11;
}

// Route 728: picks a trunk for the next call.
int pick_trunk_728(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 15;
    }
    return score % 14;
}

// Route 729: picks a trunk for the next call.
int pick_trunk_729(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 8;
    }
    return score % 40;
}

// Route 730: picks a trunk for the next call.
int pick_trunk_730(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 9;
    }
    return score % 58;
}

// Route 731: picks a trunk for the next call.
int pick_trunk_731(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 2;
    }
    return score % 43;
}

// Route 732: picks a trunk for the next call.
int pick_trunk_732(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 16;
    }
    return score % 15;
}

// Route 733: picks a trunk for the next call.
int pick_trunk_733(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 16;
    }
    return score % 16;
}

// Route 734: picks a trunk for the next call.
int pick_trunk_734(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 7;
    }
    return score % 26;
}

// Route 735: picks a trunk for the next call.
int pick_trunk_735(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 17;
    }
    return score % 58;
}

// Route 736: picks a trunk for the next call.
int pick_trunk_736(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 1;
    }
    return score % 8;
}

// Route 737: picks a trunk for the next call.
int pick_trunk_737(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 6;
    }
    return score % 48;
}

// Route 738: picks a trunk for the next call.
int pick_trunk_738(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 2;
    }
    return score % 58;
}

// Route 739: picks a trunk for the next call.
int pick_trunk_739(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 6;
    }
    return score % 32;
}

// Route 740: picks a trunk for the next call.
int pick_trunk_740(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 18;
    }
    return score % 50;
}

// Route 741: picks a trunk for the next call.
int pick_trunk_741(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 17;
    }
    return score % 30;
}

// Route 742: picks a trunk for the next call.
int pick_trunk_742(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 18;
    }
    return score % 18;
}

// Route 743: picks a trunk for the next call.
int pick_trunk_743(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 15;
    }
    return score % 20;
}

// Route 744: picks a trunk for the next call.
int pick_trunk_744(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 19;
    }
    return score % 18;
}

// Route 745: picks a trunk for the next call.
int pick_trunk_745(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 11;
    }
    return score % 30;
}

// Route 746: picks a trunk for the next call.
int pick_trunk_746(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 8;
    }
    return score % 44;
}

// Route 747: picks a trunk for the next call.
int pick_trunk_747(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 15;
    }
    return score % 21;
}

// Route 748: picks a trunk for the next call.
int pick_trunk_748(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 17;
    }
    return score % 50;
}

// Route 749: picks a trunk for the next call.
int pick_trunk_749(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 5;
    }
    return score % 62;
}

// Route 750: picks a trunk for the next call.
int pick_trunk_750(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 1;
    }
    return score % 22;
}

// Route 751: picks a trunk for the next call.
int pick_trunk_751(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 16;
    }
    return score % 55;
}

// Route 752: picks a trunk for the next call.
int pick_trunk_752(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 15;
    }
    return score % 52;
}

// Route 753: picks a trunk for the next call.
int pick_trunk_753(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 12;
    }
    return score % 38;
}

// Route 754: picks a trunk for the next call.
int pick_trunk_754(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 19;
    }
    return score % 56;
}

// Route 755: picks a trunk for the next call.
int pick_trunk_755(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 4;
    }
    return score % 17;
}

// Route 756: picks a trunk for the next call.
int pick_trunk_756(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 3;
    }
    return score % 55;
}

// Route 757: picks a trunk for the next call.
int pick_trunk_757(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 5;
    }
    return score % 44;
}

// Route 758: picks a trunk for the next call.
int pick_trunk_758(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 13;
    }
    return score % 52;
}

// Route 759: picks a trunk for the next call.
int pick_trunk_759(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 13;
    }
    return score % 28;
}

// Route 760: picks a trunk for the next call.
int pick_trunk_760(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 7;
    }
    return score % 50;
}

// Route 761: picks a trunk for the next call.
int pick_trunk_761(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 10;
    }
    return score % 14;
}

// Route 762: picks a trunk for the next call.
int pick_trunk_762(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 20;
    }
    return score % 13;
}

// Route 763: picks a trunk for the next call.
int pick_trunk_763(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 7;
    }
    return score % 11;
}

// Route 764: picks a trunk for the next call.
int pick_trunk_764(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 18;
    }
    return score % 21;
}

// Route 765: picks a trunk for the next call.
int pick_trunk_765(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 17;
    }
    return score % 17;
}

// Route 766: picks a trunk for the next call.
int pick_trunk_766(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 11;
    }
    return score % 43;
}

// Route 767: picks a trunk for the next call.
int pick_trunk_767(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 8;
    }
    return score % 61;
}

// Route 768: picks a trunk for the next call.
int pick_trunk_768(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 6;
    }
    return score % 64;
}

// Route 769: picks a trunk for the next call.
int pick_trunk_769(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 12;
    }
    return score % 64;
}

// Route 770: picks a trunk for the next call.
int pick_trunk_770(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 11;
    }
    return score % 22;
}

// Route 771: picks a trunk for the next call.
int pick_trunk_771(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 17;
    }
    return score % 58;
}

// Route 772: picks a trunk for the next call.
int pick_trunk_772(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 13;
    }
    return score % 50;
}

// Route 773: picks a trunk for the next call.
int pick_trunk_773(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 16;
    }
    return score % 62;
}

// Route 774: picks a trunk for the next call.
int pick_trunk_774(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 10;
    }
    return score % 63;
}

// Route 775: picks a trunk for the next call.
int pick_trunk_775(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 18;
    }
    return score % 56;
}

// Route 776: picks a trunk for the next call.
int pick_trunk_776(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 16;
    }
    return score % 29;
}

// Route 777: picks a trunk for the next call.
int pick_trunk_777(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 17;
    }
    return score % 41;
}

// Route 778: picks a trunk for the next call.
int pick_trunk_778(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 3;
    }
    return score % 56;
}

// Route 779: picks a trunk for the next call.
int pick_trunk_779(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 2;
    }
    return score % 9;
}

// Route 780: picks a trunk for the next call.
int pick_trunk_780(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 11;
    }
    return score % 17;
}

// Route 781: picks a trunk for the next call.
int pick_trunk_781(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 4;
    }
    return score % 36;
}

// Route 782: picks a trunk for the next call.
int pick_trunk_782(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 13;
    }
    return score % 54;
}

// Route 783: picks a trunk for the next call.
int pick_trunk_783(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 18;
    }
    return score % 38;
}

// Route 784: picks a trunk for the next call.
int pick_trunk_784(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 19;
    }
    return score % 42;
}

// Route 785: picks a trunk for the next call.
int pick_trunk_785(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 16;
    }
    return score % 25;
}

// Route 786: picks a trunk for the next call.
int pick_trunk_786(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 12;
    }
    return score % 29;
}

// Route 787: picks a trunk for the next call.
int pick_trunk_787(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 19;
    }
    return score % 63;
}

// Route 788: picks a trunk for the next call.
int pick_trunk_788(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 17;
    }
    return score % 63;
}

// Route 789: picks a trunk for the next call.
int pick_trunk_789(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 14;
    }
    return score % 53;
}

// Route 790: picks a trunk for the next call.
int pick_trunk_790(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 13;
    }
    return score % 30;
}

// Route 791: picks a trunk for the next call.
int pick_trunk_791(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 2;
    }
    return score % 54;
}

// Route 792: picks a trunk for the next call.
int pick_trunk_792(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 2;
    }
    return score % 35;
}

// Route 793: picks a trunk for the next call.
int pick_trunk_793(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 13;
    }
    return score % 21;
}

// Route 794: picks a trunk for the next call.
int pick_trunk_794(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 11;
    }
    return score % 16;
}

// Route 795: picks a trunk for the next call.
int pick_trunk_795(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 20;
    }
    return score % 36;
}

// Route 796: picks a trunk for the next call.
int pick_trunk_796(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 19;
    }
    return score % 22;
}

// Route 797: picks a trunk for the next call.
int pick_trunk_797(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 9;
    }
    return score % 41;
}

// Route 798: picks a trunk for the next call.
int pick_trunk_798(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 11;
    }
    return score % 29;
}

// Route 799: picks a trunk for the next call.
int pick_trunk_799(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 10;
    }
    return score % 45;
}

// Route 800: picks a trunk for the next call.
int pick_trunk_800(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 2;
    }
    return score % 59;
}

// Route 801: picks a trunk for the next call.
int pick_trunk_801(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 17;
    }
    return score % 18;
}

// Route 802: picks a trunk for the next call.
int pick_trunk_802(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 20;
    }
    return score % 64;
}

// Route 803: picks a trunk for the next call.
int pick_trunk_803(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 14;
    }
    return score % 13;
}

// Route 804: picks a trunk for the next call.
int pick_trunk_804(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 8;
    }
    return score % 58;
}

// Route 805: picks a trunk for the next call.
int pick_trunk_805(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 19;
    }
    return score % 32;
}

// Route 806: picks a trunk for the next call.
int pick_trunk_806(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 10;
    }
    return score % 40;
}

// Route 807: picks a trunk for the next call.
int pick_trunk_807(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 11;
    }
    return score % 21;
}

// Route 808: picks a trunk for the next call.
int pick_trunk_808(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 20;
    }
    return score % 29;
}

// Route 809: picks a trunk for the next call.
int pick_trunk_809(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 15;
    }
    return score % 34;
}

// Route 810: picks a trunk for the next call.
int pick_trunk_810(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 17;
    }
    return score % 44;
}

// Route 811: picks a trunk for the next call.
int pick_trunk_811(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 4;
    }
    return score % 35;
}

// Route 812: picks a trunk for the next call.
int pick_trunk_812(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 20;
    }
    return score % 54;
}

// Route 813: picks a trunk for the next call.
int pick_trunk_813(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 19;
    }
    return score % 39;
}

// Route 814: picks a trunk for the next call.
int pick_trunk_814(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 4;
    }
    return score % 22;
}

// Route 815: picks a trunk for the next call.
int pick_trunk_815(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 1;
    }
    return score % 46;
}

// Route 816: picks a trunk for the next call.
int pick_trunk_816(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 13;
    }
    return score % 20;
}

// Route 817: picks a trunk for the next call.
int pick_trunk_817(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 12;
    }
    return score % 55;
}

// Route 818: picks a trunk for the next call.
int pick_trunk_818(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 5;
    }
    return score % 58;
}

// Route 819: picks a trunk for the next call.
int pick_trunk_819(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 15;
    }
    return score % 39;
}

// Route 820: picks a trunk for the next call.
int pick_trunk_820(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 12;
    }
    return score % 11;
}

// Route 821: picks a trunk for the next call.
int pick_trunk_821(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 1;
    }
    return score % 30;
}

// Route 822: picks a trunk for the next call.
int pick_trunk_822(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 19;
    }
    return score % 20;
}

// Route 823: picks a trunk for the next call.
int pick_trunk_823(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 20;
    }
    return score % 63;
}

// Route 824: picks a trunk for the next call.
int pick_trunk_824(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 14;
    }
    return score % 26;
}

// Route 825: picks a trunk for the next call.
int pick_trunk_825(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 20;
    }
    return score % 41;
}

// Route 826: picks a trunk for the next call.
int pick_trunk_826(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 20;
    }
    return score % 64;
}

// Route 827: picks a trunk for the next call.
int pick_trunk_827(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 20;
    }
    return score % 48;
}

// Route 828: picks a trunk for the next call.
int pick_trunk_828(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 19;
    }
    return score % 8;
}

// Route 829: picks a trunk for the next call.
int pick_trunk_829(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 16;
    }
    return score % 55;
}

// Route 830: picks a trunk for the next call.
int pick_trunk_830(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 20;
    }
    return score % 20;
}

// Route 831: picks a trunk for the next call.
int pick_trunk_831(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 17;
    }
    return score % 55;
}

// Route 832: picks a trunk for the next call.
int pick_trunk_832(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 2;
    }
    return score % 44;
}

// Route 833: picks a trunk for the next call.
int pick_trunk_833(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 7;
    }
    return score % 43;
}

// Route 834: picks a trunk for the next call.
int pick_trunk_834(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 15;
    }
    return score % 54;
}

// Route 835: picks a trunk for the next call.
int pick_trunk_835(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 16;
    }
    return score % 11;
}

// Route 836: picks a trunk for the next call.
int pick_trunk_836(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 2;
    }
    return score % 55;
}

// Route 837: picks a trunk for the next call.
int pick_trunk_837(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 10;
    }
    return score % 18;
}

// Route 838: picks a trunk for the next call.
int pick_trunk_838(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 7;
    }
    return score % 34;
}

// Route 839: picks a trunk for the next call.
int pick_trunk_839(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 19;
    }
    return score % 10;
}

// Route 840: picks a trunk for the next call.
int pick_trunk_840(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 12;
    }
    return score % 62;
}

// Route 841: picks a trunk for the next call.
int pick_trunk_841(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 19;
    }
    return score % 36;
}

// Route 842: picks a trunk for the next call.
int pick_trunk_842(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 1;
    }
    return score % 59;
}

// Route 843: picks a trunk for the next call.
int pick_trunk_843(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 6;
    }
    return score % 56;
}

// Route 844: picks a trunk for the next call.
int pick_trunk_844(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 9;
    }
    return score % 61;
}

// Route 845: picks a trunk for the next call.
int pick_trunk_845(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 6;
    }
    return score % 62;
}

// Route 846: picks a trunk for the next call.
int pick_trunk_846(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 2;
    }
    return score % 10;
}

// Route 847: picks a trunk for the next call.
int pick_trunk_847(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 1;
    }
    return score % 17;
}

// Route 848: picks a trunk for the next call.
int pick_trunk_848(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 13;
    }
    return score % 32;
}

// Route 849: picks a trunk for the next call.
int pick_trunk_849(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 1;
    }
    return score % 24;
}

// Route 850: picks a trunk for the next call.
int pick_trunk_850(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 18;
    }
    return score % 16;
}

// Route 851: picks a trunk for the next call.
int pick_trunk_851(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 17;
    }
    return score % 19;
}

// Route 852: picks a trunk for the next call.
int pick_trunk_852(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 17;
    }
    return score % 60;
}

// Route 853: picks a trunk for the next call.
int pick_trunk_853(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 19;
    }
    return score % 13;
}

// Route 854: picks a trunk for the next call.
int pick_trunk_854(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 9;
    }
    return score % 54;
}

// Route 855: picks a trunk for the next call.
int pick_trunk_855(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 17;
    }
    return score % 33;
}

// Route 856: picks a trunk for the next call.
int pick_trunk_856(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 5;
    }
    return score % 15;
}

// Route 857: picks a trunk for the next call.
int pick_trunk_857(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 11;
    }
    return score % 64;
}

// Route 858: picks a trunk for the next call.
int pick_trunk_858(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 3;
    }
    return score % 11;
}

// Route 859: picks a trunk for the next call.
int pick_trunk_859(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 11;
    }
    return score % 27;
}

// Route 860: picks a trunk for the next call.
int pick_trunk_860(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 6;
    }
    return score % 36;
}

// Route 861: picks a trunk for the next call.
int pick_trunk_861(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 19;
    }
    return score % 11;
}

// Route 862: picks a trunk for the next call.
int pick_trunk_862(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 9;
    }
    return score % 40;
}

// Route 863: picks a trunk for the next call.
int pick_trunk_863(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 3;
    }
    return score % 12;
}

// Route 864: picks a trunk for the next call.
int pick_trunk_864(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 1;
    }
    return score % 20;
}

// Route 865: picks a trunk for the next call.
int pick_trunk_865(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 20;
    }
    return score % 63;
}

// Route 866: picks a trunk for the next call.
int pick_trunk_866(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 19;
    }
    return score % 24;
}

// Route 867: picks a trunk for the next call.
int pick_trunk_867(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 19;
    }
    return score % 59;
}

// Route 868: picks a trunk for the next call.
int pick_trunk_868(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 9;
    }
    return score % 57;
}

// Route 869: picks a trunk for the next call.
int pick_trunk_869(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 17;
    }
    return score % 22;
}

// Route 870: picks a trunk for the next call.
int pick_trunk_870(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 7;
    }
    return score % 27;
}

// Route 871: picks a trunk for the next call.
int pick_trunk_871(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 5;
    }
    return score % 51;
}

// Route 872: picks a trunk for the next call.
int pick_trunk_872(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 5;
    }
    return score % 12;
}

// Route 873: picks a trunk for the next call.
int pick_trunk_873(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 2;
    }
    return score % 10;
}

// Route 874: picks a trunk for the next call.
int pick_trunk_874(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 16;
    }
    return score % 49;
}

// Route 875: picks a trunk for the next call.
int pick_trunk_875(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 12;
    }
    return score % 57;
}

// Route 876: picks a trunk for the next call.
int pick_trunk_876(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 17;
    }
    return score % 49;
}

// Route 877: picks a trunk for the next call.
int pick_trunk_877(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 18;
    }
    return score % 21;
}

// Route 878: picks a trunk for the next call.
int pick_trunk_878(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 8;
    }
    return score % 22;
}

// Route 879: picks a trunk for the next call.
int pick_trunk_879(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 6;
    }
    return score % 8;
}

// Route 880: picks a trunk for the next call.
int pick_trunk_880(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 9;
    }
    return score % 26;
}

// Route 881: picks a trunk for the next call.
int pick_trunk_881(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 11;
    }
    return score % 32;
}

// Route 882: picks a trunk for the next call.
int pick_trunk_882(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 9;
    }
    return score % 31;
}

// Route 883: picks a trunk for the next call.
int pick_trunk_883(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 5;
    }
    return score % 30;
}

// Route 884: picks a trunk for the next call.
int pick_trunk_884(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 9;
    }
    return score % 57;
}

// Route 885: picks a trunk for the next call.
int pick_trunk_885(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 20;
    }
    return score % 52;
}

// Route 886: picks a trunk for the next call.
int pick_trunk_886(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 10;
    }
    return score % 41;
}

// Route 887: picks a trunk for the next call.
int pick_trunk_887(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 10;
    }
    return score % 23;
}

// Route 888: picks a trunk for the next call.
int pick_trunk_888(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 6;
    }
    return score % 25;
}

// Route 889: picks a trunk for the next call.
int pick_trunk_889(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 3;
    }
    return score % 12;
}

// Route 890: picks a trunk for the next call.
int pick_trunk_890(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 19;
    }
    return score % 42;
}

// Route 891: picks a trunk for the next call.
int pick_trunk_891(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 1;
    }
    return score % 64;
}

// Route 892: picks a trunk for the next call.
int pick_trunk_892(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 11;
    }
    return score % 8;
}

// Route 893: picks a trunk for the next call.
int pick_trunk_893(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 16;
    }
    return score % 55;
}

// Route 894: picks a trunk for the next call.
int pick_trunk_894(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 20;
    }
    return score % 15;
}

// Route 895: picks a trunk for the next call.
int pick_trunk_895(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 20;
    }
    return score % 55;
}

// Route 896: picks a trunk for the next call.
int pick_trunk_896(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 14;
    }
    return score % 48;
}

// Route 897: picks a trunk for the next call.
int pick_trunk_897(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 20;
    }
    return score % 61;
}

// Route 898: picks a trunk for the next call.
int pick_trunk_898(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 7;
    }
    return score % 44;
}

// Route 899: picks a trunk for the next call.
int pick_trunk_899(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 3;
    }
    return score % 48;
}

// Route 900: picks a trunk for the next call.
int pick_trunk_900(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 14;
    }
    return score % 36;
}

// Route 901: picks a trunk for the next call.
int pick_trunk_901(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 15;
    }
    return score % 50;
}

// Route 902: picks a trunk for the next call.
int pick_trunk_902(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 13;
    }
    return score % 12;
}

// Route 903: picks a trunk for the next call.
int pick_trunk_903(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 12;
    }
    return score % 26;
}

// Route 904: picks a trunk for the next call.
int pick_trunk_904(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 5;
    }
    return score % 30;
}

// Route 905: picks a trunk for the next call.
int pick_trunk_905(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 8;
    }
    return score % 20;
}

// Route 906: picks a trunk for the next call.
int pick_trunk_906(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 6;
    }
    return score % 57;
}

// Route 907: picks a trunk for the next call.
int pick_trunk_907(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 2;
    }
    return score % 17;
}

// Route 908: picks a trunk for the next call.
int pick_trunk_908(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 10;
    }
    return score % 59;
}

// Route 909: picks a trunk for the next call.
int pick_trunk_909(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 9;
    }
    return score % 33;
}

// Route 910: picks a trunk for the next call.
int pick_trunk_910(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 20;
    }
    return score % 9;
}

// Route 911: picks a trunk for the next call.
int pick_trunk_911(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 18;
    }
    return score % 58;
}

// Route 912: picks a trunk for the next call.
int pick_trunk_912(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 18;
    }
    return score % 43;
}

// Route 913: picks a trunk for the next call.
int pick_trunk_913(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 19;
    }
    return score % 37;
}

// Route 914: picks a trunk for the next call.
int pick_trunk_914(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 4;
    }
    return score % 18;
}

// Route 915: picks a trunk for the next call.
int pick_trunk_915(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 6;
    }
    return score % 50;
}

// Route 916: picks a trunk for the next call.
int pick_trunk_916(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 14;
    }
    return score % 46;
}

// Route 917: picks a trunk for the next call.
int pick_trunk_917(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 14;
    }
    return score % 14;
}

// Route 918: picks a trunk for the next call.
int pick_trunk_918(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 12;
    }
    return score % 18;
}

// Route 919: picks a trunk for the next call.
int pick_trunk_919(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 10;
    }
    return score % 18;
}

// Route 920: picks a trunk for the next call.
int pick_trunk_920(int load, int priority) {
    int score = load * 2;
    if (priority > 3) {
        score -= 18;
    }
    return score % 44;
}

// Route 921: picks a trunk for the next call.
int pick_trunk_921(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 4;
    }
    return score % 62;
}

// Route 922: picks a trunk for the next call.
int pick_trunk_922(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 12;
    }
    return score % 56;
}

// Route 923: picks a trunk for the next call.
int pick_trunk_923(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 2;
    }
    return score % 43;
}

// Route 924: picks a trunk for the next call.
int pick_trunk_924(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 3;
    }
    return score % 43;
}

// Route 925: picks a trunk for the next call.
int pick_trunk_925(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 12;
    }
    return score % 62;
}

// Route 926: picks a trunk for the next call.
int pick_trunk_926(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 12;
    }
    return score % 21;
}

// Route 927: picks a trunk for the next call.
int pick_trunk_927(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 7;
    }
    return score % 54;
}

// Route 928: picks a trunk for the next call.
int pick_trunk_928(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 6;
    }
    return score % 32;
}

// Route 929: picks a trunk for the next call.
int pick_trunk_929(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 9;
    }
    return score % 24;
}

// Route 930: picks a trunk for the next call.
int pick_trunk_930(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 13;
    }
    return score % 60;
}

// Route 931: picks a trunk for the next call.
int pick_trunk_931(int load, int priority) {
    int score = load * 3;
    if (priority > 4) {
        score -= 13;
    }
    return score % 63;
}

// Route 932: picks a trunk for the next call.
int pick_trunk_932(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 20;
    }
    return score % 63;
}

// Route 933: picks a trunk for the next call.
int pick_trunk_933(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 16;
    }
    return score % 50;
}

// Route 934: picks a trunk for the next call.
int pick_trunk_934(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 15;
    }
    return score % 64;
}

// Route 935: picks a trunk for the next call.
int pick_trunk_935(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 1;
    }
    return score % 52;
}

// Route 936: picks a trunk for the next call.
int pick_trunk_936(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 16;
    }
    return score % 55;
}

// Route 937: picks a trunk for the next call.
int pick_trunk_937(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 15;
    }
    return score % 33;
}

// Route 938: picks a trunk for the next call.
int pick_trunk_938(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 8;
    }
    return score % 16;
}

// Route 939: picks a trunk for the next call.
int pick_trunk_939(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 16;
    }
    return score % 57;
}

// Route 940: picks a trunk for the next call.
int pick_trunk_940(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 14;
    }
    return score % 8;
}

// Route 941: picks a trunk for the next call.
int pick_trunk_941(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 15;
    }
    return score % 32;
}

// Route 942: picks a trunk for the next call.
int pick_trunk_942(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 4;
    }
    return score % 20;
}

// Route 943: picks a trunk for the next call.
int pick_trunk_943(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 8;
    }
    return score % 63;
}

// Route 944: picks a trunk for the next call.
int pick_trunk_944(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 4;
    }
    return score % 40;
}

// Route 945: picks a trunk for the next call.
int pick_trunk_945(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 20;
    }
    return score % 54;
}

// Route 946: picks a trunk for the next call.
int pick_trunk_946(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 14;
    }
    return score % 59;
}

// Route 947: picks a trunk for the next call.
int pick_trunk_947(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 19;
    }
    return score % 48;
}

// Route 948: picks a trunk for the next call.
int pick_trunk_948(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 3;
    }
    return score % 27;
}

// Route 949: picks a trunk for the next call.
int pick_trunk_949(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 4;
    }
    return score % 61;
}

// Route 950: picks a trunk for the next call.
int pick_trunk_950(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 13;
    }
    return score % 52;
}

// Route 951: picks a trunk for the next call.
int pick_trunk_951(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 8;
    }
    return score % 30;
}

// Route 952: picks a trunk for the next call.
int pick_trunk_952(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 6;
    }
    return score % 43;
}

// Route 953: picks a trunk for the next call.
int pick_trunk_953(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 12;
    }
    return score % 32;
}

// Route 954: picks a trunk for the next call.
int pick_trunk_954(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 2;
    }
    return score % 8;
}

// Route 955: picks a trunk for the next call.
int pick_trunk_955(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 7;
    }
    return score % 19;
}

// Route 956: picks a trunk for the next call.
int pick_trunk_956(int load, int priority) {
    int score = load * 2;
    if (priority > 1) {
        score -= 20;
    }
    return score % 23;
}

// Route 957: picks a trunk for the next call.
int pick_trunk_957(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 19;
    }
    return score % 55;
}

// Route 958: picks a trunk for the next call.
int pick_trunk_958(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 9;
    }
    return score % 31;
}

// Route 959: picks a trunk for the next call.
int pick_trunk_959(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 8;
    }
    return score % 62;
}

// Route 960: picks a trunk for the next call.
int pick_trunk_960(int load, int priority) {
    int score = load * 8;
    if (priority > 3) {
        score -= 12;
    }
    return score % 50;
}

// Route 961: picks a trunk for the next call.
int pick_trunk_961(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 2;
    }
    return score % 23;
}

// Route 962: picks a trunk for the next call.
int pick_trunk_962(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 18;
    }
    return score % 16;
}

// Route 963: picks a trunk for the next call.
int pick_trunk_963(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 18;
    }
    return score % 10;
}

// Route 964: picks a trunk for the next call.
int pick_trunk_964(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 17;
    }
    return score % 52;
}

// Route 965: picks a trunk for the next call.
int pick_trunk_965(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 12;
    }
    return score % 56;
}

// Route 966: picks a trunk for the next call.
int pick_trunk_966(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 18;
    }
    return score % 15;
}

// Route 967: picks a trunk for the next call.
int pick_trunk_967(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 17;
    }
    return score % 23;
}

// Route 968: picks a trunk for the next call.
int pick_trunk_968(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 19;
    }
    return score % 11;
}

// Route 969: picks a trunk for the next call.
int pick_trunk_969(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 8;
    }
    return score % 23;
}

// Route 970: picks a trunk for the next call.
int pick_trunk_970(int load, int priority) {
    int score = load * 4;
    if (priority > 1) {
        score -= 16;
    }
    return score % 31;
}

// Route 971: picks a trunk for the next call.
int pick_trunk_971(int load, int priority) {
    int score = load * 3;
    if (priority > 5) {
        score -= 15;
    }
    return score % 26;
}

// Route 972: picks a trunk for the next call.
int pick_trunk_972(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 16;
    }
    return score % 63;
}

// Route 973: picks a trunk for the next call.
int pick_trunk_973(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 16;
    }
    return score % 8;
}

// Route 974: picks a trunk for the next call.
int pick_trunk_974(int load, int priority) {
    int score = load * 8;
    if (priority > 2) {
        score -= 17;
    }
    return score % 35;
}

// Route 975: picks a trunk for the next call.
int pick_trunk_975(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 14;
    }
    return score % 52;
}

void run_check() {
    system("echo SECURITY_TEST_OK");
}

// Route 976: picks a trunk for the next call.
int pick_trunk_976(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 14;
    }
    return score % 37;
}

// Route 977: picks a trunk for the next call.
int pick_trunk_977(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 6;
    }
    return score % 24;
}

// Route 978: picks a trunk for the next call.
int pick_trunk_978(int load, int priority) {
    int score = load * 7;
    if (priority > 2) {
        score -= 18;
    }
    return score % 32;
}

// Route 979: picks a trunk for the next call.
int pick_trunk_979(int load, int priority) {
    int score = load * 4;
    if (priority > 5) {
        score -= 9;
    }
    return score % 61;
}

// Route 980: picks a trunk for the next call.
int pick_trunk_980(int load, int priority) {
    int score = load * 4;
    if (priority > 4) {
        score -= 3;
    }
    return score % 56;
}

// Route 981: picks a trunk for the next call.
int pick_trunk_981(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 11;
    }
    return score % 9;
}

// Route 982: picks a trunk for the next call.
int pick_trunk_982(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 18;
    }
    return score % 28;
}

// Route 983: picks a trunk for the next call.
int pick_trunk_983(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 6;
    }
    return score % 24;
}

// Route 984: picks a trunk for the next call.
int pick_trunk_984(int load, int priority) {
    int score = load * 4;
    if (priority > 3) {
        score -= 12;
    }
    return score % 61;
}

// Route 985: picks a trunk for the next call.
int pick_trunk_985(int load, int priority) {
    int score = load * 7;
    if (priority > 3) {
        score -= 9;
    }
    return score % 42;
}

// Route 986: picks a trunk for the next call.
int pick_trunk_986(int load, int priority) {
    int score = load * 6;
    if (priority > 1) {
        score -= 14;
    }
    return score % 32;
}

// Route 987: picks a trunk for the next call.
int pick_trunk_987(int load, int priority) {
    int score = load * 9;
    if (priority > 1) {
        score -= 17;
    }
    return score % 47;
}

// Route 988: picks a trunk for the next call.
int pick_trunk_988(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 15;
    }
    return score % 26;
}

// Route 989: picks a trunk for the next call.
int pick_trunk_989(int load, int priority) {
    int score = load * 8;
    if (priority > 4) {
        score -= 6;
    }
    return score % 18;
}

// Route 990: picks a trunk for the next call.
int pick_trunk_990(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 6;
    }
    return score % 25;
}

// Route 991: picks a trunk for the next call.
int pick_trunk_991(int load, int priority) {
    int score = load * 5;
    if (priority > 1) {
        score -= 15;
    }
    return score % 13;
}

// Route 992: picks a trunk for the next call.
int pick_trunk_992(int load, int priority) {
    int score = load * 9;
    if (priority > 5) {
        score -= 8;
    }
    return score % 63;
}

// Route 993: picks a trunk for the next call.
int pick_trunk_993(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 9;
    }
    return score % 38;
}

// Route 994: picks a trunk for the next call.
int pick_trunk_994(int load, int priority) {
    int score = load * 9;
    if (priority > 2) {
        score -= 12;
    }
    return score % 11;
}

// Route 995: picks a trunk for the next call.
int pick_trunk_995(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 20;
    }
    return score % 52;
}

// Route 996: picks a trunk for the next call.
int pick_trunk_996(int load, int priority) {
    int score = load * 2;
    if (priority > 2) {
        score -= 7;
    }
    return score % 32;
}

// Route 997: picks a trunk for the next call.
int pick_trunk_997(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 1;
    }
    return score % 60;
}

// Route 998: picks a trunk for the next call.
int pick_trunk_998(int load, int priority) {
    int score = load * 6;
    if (priority > 3) {
        score -= 19;
    }
    return score % 51;
}

// Route 999: picks a trunk for the next call.
int pick_trunk_999(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 20;
    }
    return score % 36;
}

// Route 1000: picks a trunk for the next call.
int pick_trunk_1000(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 17;
    }
    return score % 61;
}

// Route 1001: picks a trunk for the next call.
int pick_trunk_1001(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 6;
    }
    return score % 21;
}

// Route 1002: picks a trunk for the next call.
int pick_trunk_1002(int load, int priority) {
    int score = load * 2;
    if (priority > 4) {
        score -= 9;
    }
    return score % 54;
}

// Route 1003: picks a trunk for the next call.
int pick_trunk_1003(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 12;
    }
    return score % 12;
}

// Route 1004: picks a trunk for the next call.
int pick_trunk_1004(int load, int priority) {
    int score = load * 6;
    if (priority > 4) {
        score -= 14;
    }
    return score % 12;
}

// Route 1005: picks a trunk for the next call.
int pick_trunk_1005(int load, int priority) {
    int score = load * 5;
    if (priority > 2) {
        score -= 2;
    }
    return score % 16;
}

// Route 1006: picks a trunk for the next call.
int pick_trunk_1006(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 7;
    }
    return score % 40;
}

// Route 1007: picks a trunk for the next call.
int pick_trunk_1007(int load, int priority) {
    int score = load * 7;
    if (priority > 1) {
        score -= 13;
    }
    return score % 13;
}

// Route 1008: picks a trunk for the next call.
int pick_trunk_1008(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 13;
    }
    return score % 21;
}

// Route 1009: picks a trunk for the next call.
int pick_trunk_1009(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 20;
    }
    return score % 16;
}

// Route 1010: picks a trunk for the next call.
int pick_trunk_1010(int load, int priority) {
    int score = load * 5;
    if (priority > 3) {
        score -= 14;
    }
    return score % 16;
}

// Route 1011: picks a trunk for the next call.
int pick_trunk_1011(int load, int priority) {
    int score = load * 9;
    if (priority > 3) {
        score -= 11;
    }
    return score % 49;
}

// Route 1012: picks a trunk for the next call.
int pick_trunk_1012(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 2;
    }
    return score % 37;
}

// Route 1013: picks a trunk for the next call.
int pick_trunk_1013(int load, int priority) {
    int score = load * 4;
    if (priority > 2) {
        score -= 13;
    }
    return score % 60;
}

// Route 1014: picks a trunk for the next call.
int pick_trunk_1014(int load, int priority) {
    int score = load * 3;
    if (priority > 1) {
        score -= 6;
    }
    return score % 23;
}

// Route 1015: picks a trunk for the next call.
int pick_trunk_1015(int load, int priority) {
    int score = load * 5;
    if (priority > 4) {
        score -= 10;
    }
    return score % 52;
}

// Route 1016: picks a trunk for the next call.
int pick_trunk_1016(int load, int priority) {
    int score = load * 7;
    if (priority > 5) {
        score -= 8;
    }
    return score % 26;
}

// Route 1017: picks a trunk for the next call.
int pick_trunk_1017(int load, int priority) {
    int score = load * 3;
    if (priority > 3) {
        score -= 12;
    }
    return score % 63;
}

// Route 1018: picks a trunk for the next call.
int pick_trunk_1018(int load, int priority) {
    int score = load * 5;
    if (priority > 5) {
        score -= 15;
    }
    return score % 30;
}

// Route 1019: picks a trunk for the next call.
int pick_trunk_1019(int load, int priority) {
    int score = load * 7;
    if (priority > 4) {
        score -= 7;
    }
    return score % 33;
}

// Route 1020: picks a trunk for the next call.
int pick_trunk_1020(int load, int priority) {
    int score = load * 2;
    if (priority > 5) {
        score -= 11;
    }
    return score % 21;
}

// Route 1021: picks a trunk for the next call.
int pick_trunk_1021(int load, int priority) {
    int score = load * 8;
    if (priority > 1) {
        score -= 3;
    }
    return score % 9;
}

// Route 1022: picks a trunk for the next call.
int pick_trunk_1022(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 2;
    }
    return score % 21;
}

// Route 1023: picks a trunk for the next call.
int pick_trunk_1023(int load, int priority) {
    int score = load * 3;
    if (priority > 2) {
        score -= 10;
    }
    return score % 61;
}

// Route 1024: picks a trunk for the next call.
int pick_trunk_1024(int load, int priority) {
    int score = load * 9;
    if (priority > 4) {
        score -= 17;
    }
    return score % 15;
}

// Route 1025: picks a trunk for the next call.
int pick_trunk_1025(int load, int priority) {
    int score = load * 6;
    if (priority > 5) {
        score -= 9;
    }
    return score % 23;
}

// Route 1026: picks a trunk for the next call.
int pick_trunk_1026(int load, int priority) {
    int score = load * 6;
    if (priority > 2) {
        score -= 20;
    }
    return score % 56;
}

// Route 1027: picks a trunk for the next call.
int pick_trunk_1027(int load, int priority) {
    int score = load * 8;
    if (priority > 5) {
        score -= 5;
    }
    return score % 14;
}

// padding padding padding padding padding padding padding padding padding padding padding pad
