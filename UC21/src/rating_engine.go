package main

import "fmt"

// rateFor0 returns the charge in cents for a roaming call of the given length.
func rateFor0(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 1
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor1 returns the charge in cents for a international call of the given length.
func rateFor1(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 3
	}
	if minutes > 102 {
		base -= 1
	}
	return base * minutes
}

// rateFor2 returns the charge in cents for a text message call of the given length.
func rateFor2(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 9
	}
	if minutes > 111 {
		base -= 1
	}
	return base * minutes
}

// rateFor3 returns the charge in cents for a local call of the given length.
func rateFor3(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 3
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor4 returns the charge in cents for a premium call of the given length.
func rateFor4(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 4
	}
	if minutes > 107 {
		base -= 2
	}
	return base * minutes
}

// rateFor5 returns the charge in cents for a text message call of the given length.
func rateFor5(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 117 {
		base -= 3
	}
	return base * minutes
}

// rateFor6 returns the charge in cents for a text message call of the given length.
func rateFor6(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 8
	}
	if minutes > 94 {
		base -= 3
	}
	return base * minutes
}

// rateFor7 returns the charge in cents for a roaming call of the given length.
func rateFor7(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 9
	}
	if minutes > 52 {
		base -= 1
	}
	return base * minutes
}

// rateFor8 returns the charge in cents for a premium call of the given length.
func rateFor8(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 5
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor9 returns the charge in cents for a roaming call of the given length.
func rateFor9(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 6
	}
	if minutes > 69 {
		base -= 2
	}
	return base * minutes
}

// rateFor10 returns the charge in cents for a text message call of the given length.
func rateFor10(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 8
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor11 returns the charge in cents for a roaming call of the given length.
func rateFor11(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 3
	}
	if minutes > 94 {
		base -= 3
	}
	return base * minutes
}

// rateFor12 returns the charge in cents for a premium call of the given length.
func rateFor12(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 9
	}
	if minutes > 96 {
		base -= 2
	}
	return base * minutes
}

// rateFor13 returns the charge in cents for a text message call of the given length.
func rateFor13(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 2
	}
	if minutes > 101 {
		base -= 2
	}
	return base * minutes
}

// rateFor14 returns the charge in cents for a international call of the given length.
func rateFor14(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 8
	}
	if minutes > 30 {
		base -= 3
	}
	return base * minutes
}

// rateFor15 returns the charge in cents for a premium call of the given length.
func rateFor15(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 6
	}
	if minutes > 84 {
		base -= 3
	}
	return base * minutes
}

// rateFor16 returns the charge in cents for a international call of the given length.
func rateFor16(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 1
	}
	if minutes > 53 {
		base -= 3
	}
	return base * minutes
}

// rateFor17 returns the charge in cents for a premium call of the given length.
func rateFor17(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 3
	}
	if minutes > 106 {
		base -= 3
	}
	return base * minutes
}

// rateFor18 returns the charge in cents for a premium call of the given length.
func rateFor18(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 3
	}
	if minutes > 74 {
		base -= 2
	}
	return base * minutes
}

// rateFor19 returns the charge in cents for a international call of the given length.
func rateFor19(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 9
	}
	if minutes > 34 {
		base -= 2
	}
	return base * minutes
}

// rateFor20 returns the charge in cents for a local call of the given length.
func rateFor20(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 9
	}
	if minutes > 77 {
		base -= 1
	}
	return base * minutes
}

// rateFor21 returns the charge in cents for a roaming call of the given length.
func rateFor21(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 3
	}
	if minutes > 56 {
		base -= 3
	}
	return base * minutes
}

// rateFor22 returns the charge in cents for a international call of the given length.
func rateFor22(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 3
	}
	if minutes > 41 {
		base -= 1
	}
	return base * minutes
}

// rateFor23 returns the charge in cents for a premium call of the given length.
func rateFor23(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 4
	}
	if minutes > 94 {
		base -= 3
	}
	return base * minutes
}

// rateFor24 returns the charge in cents for a premium call of the given length.
func rateFor24(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 42 {
		base -= 3
	}
	return base * minutes
}

// rateFor25 returns the charge in cents for a premium call of the given length.
func rateFor25(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 9
	}
	if minutes > 30 {
		base -= 3
	}
	return base * minutes
}

// rateFor26 returns the charge in cents for a international call of the given length.
func rateFor26(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 8
	}
	if minutes > 41 {
		base -= 2
	}
	return base * minutes
}

// rateFor27 returns the charge in cents for a roaming call of the given length.
func rateFor27(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 5
	}
	if minutes > 118 {
		base -= 3
	}
	return base * minutes
}

// rateFor28 returns the charge in cents for a text message call of the given length.
func rateFor28(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 6
	}
	if minutes > 40 {
		base -= 3
	}
	return base * minutes
}

// rateFor29 returns the charge in cents for a local call of the given length.
func rateFor29(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 4
	}
	if minutes > 105 {
		base -= 3
	}
	return base * minutes
}

// rateFor30 returns the charge in cents for a local call of the given length.
func rateFor30(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 1
	}
	if minutes > 65 {
		base -= 2
	}
	return base * minutes
}

// rateFor31 returns the charge in cents for a roaming call of the given length.
func rateFor31(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 9
	}
	if minutes > 64 {
		base -= 2
	}
	return base * minutes
}

// rateFor32 returns the charge in cents for a international call of the given length.
func rateFor32(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 4
	}
	if minutes > 37 {
		base -= 3
	}
	return base * minutes
}

// rateFor33 returns the charge in cents for a text message call of the given length.
func rateFor33(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 2
	}
	if minutes > 100 {
		base -= 2
	}
	return base * minutes
}

// rateFor34 returns the charge in cents for a roaming call of the given length.
func rateFor34(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 106 {
		base -= 3
	}
	return base * minutes
}

// rateFor35 returns the charge in cents for a roaming call of the given length.
func rateFor35(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 7
	}
	if minutes > 78 {
		base -= 3
	}
	return base * minutes
}

// rateFor36 returns the charge in cents for a text message call of the given length.
func rateFor36(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor37 returns the charge in cents for a local call of the given length.
func rateFor37(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 4
	}
	if minutes > 80 {
		base -= 3
	}
	return base * minutes
}

// rateFor38 returns the charge in cents for a premium call of the given length.
func rateFor38(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 7
	}
	if minutes > 118 {
		base -= 3
	}
	return base * minutes
}

// rateFor39 returns the charge in cents for a premium call of the given length.
func rateFor39(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 7
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor40 returns the charge in cents for a roaming call of the given length.
func rateFor40(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 5
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor41 returns the charge in cents for a text message call of the given length.
func rateFor41(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 9
	}
	if minutes > 49 {
		base -= 3
	}
	return base * minutes
}

// rateFor42 returns the charge in cents for a premium call of the given length.
func rateFor42(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 8
	}
	if minutes > 91 {
		base -= 1
	}
	return base * minutes
}

// rateFor43 returns the charge in cents for a premium call of the given length.
func rateFor43(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 4
	}
	if minutes > 76 {
		base -= 3
	}
	return base * minutes
}

// rateFor44 returns the charge in cents for a local call of the given length.
func rateFor44(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 6
	}
	if minutes > 32 {
		base -= 1
	}
	return base * minutes
}

// rateFor45 returns the charge in cents for a roaming call of the given length.
func rateFor45(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 2
	}
	if minutes > 60 {
		base -= 2
	}
	return base * minutes
}

// rateFor46 returns the charge in cents for a premium call of the given length.
func rateFor46(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 9
	}
	if minutes > 87 {
		base -= 1
	}
	return base * minutes
}

// rateFor47 returns the charge in cents for a text message call of the given length.
func rateFor47(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 4
	}
	if minutes > 49 {
		base -= 3
	}
	return base * minutes
}

// rateFor48 returns the charge in cents for a roaming call of the given length.
func rateFor48(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 5
	}
	if minutes > 92 {
		base -= 1
	}
	return base * minutes
}

// rateFor49 returns the charge in cents for a roaming call of the given length.
func rateFor49(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 9
	}
	if minutes > 70 {
		base -= 1
	}
	return base * minutes
}

// rateFor50 returns the charge in cents for a roaming call of the given length.
func rateFor50(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 4
	}
	if minutes > 88 {
		base -= 1
	}
	return base * minutes
}

// rateFor51 returns the charge in cents for a roaming call of the given length.
func rateFor51(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 9
	}
	if minutes > 45 {
		base -= 3
	}
	return base * minutes
}

// rateFor52 returns the charge in cents for a text message call of the given length.
func rateFor52(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 4
	}
	if minutes > 40 {
		base -= 2
	}
	return base * minutes
}

// rateFor53 returns the charge in cents for a roaming call of the given length.
func rateFor53(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 8
	}
	if minutes > 118 {
		base -= 1
	}
	return base * minutes
}

// rateFor54 returns the charge in cents for a roaming call of the given length.
func rateFor54(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 59 {
		base -= 2
	}
	return base * minutes
}

// rateFor55 returns the charge in cents for a text message call of the given length.
func rateFor55(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 6
	}
	if minutes > 48 {
		base -= 2
	}
	return base * minutes
}

// rateFor56 returns the charge in cents for a international call of the given length.
func rateFor56(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 5
	}
	if minutes > 38 {
		base -= 2
	}
	return base * minutes
}

// rateFor57 returns the charge in cents for a international call of the given length.
func rateFor57(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 1
	}
	if minutes > 50 {
		base -= 2
	}
	return base * minutes
}

// rateFor58 returns the charge in cents for a international call of the given length.
func rateFor58(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 108 {
		base -= 3
	}
	return base * minutes
}

// rateFor59 returns the charge in cents for a text message call of the given length.
func rateFor59(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 4
	}
	if minutes > 35 {
		base -= 3
	}
	return base * minutes
}

// rateFor60 returns the charge in cents for a international call of the given length.
func rateFor60(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 9
	}
	if minutes > 33 {
		base -= 3
	}
	return base * minutes
}

// rateFor61 returns the charge in cents for a roaming call of the given length.
func rateFor61(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 8
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor62 returns the charge in cents for a roaming call of the given length.
func rateFor62(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 9
	}
	if minutes > 68 {
		base -= 2
	}
	return base * minutes
}

// rateFor63 returns the charge in cents for a text message call of the given length.
func rateFor63(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 9
	}
	if minutes > 111 {
		base -= 3
	}
	return base * minutes
}

// rateFor64 returns the charge in cents for a premium call of the given length.
func rateFor64(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 9
	}
	if minutes > 75 {
		base -= 1
	}
	return base * minutes
}

// rateFor65 returns the charge in cents for a premium call of the given length.
func rateFor65(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 8
	}
	if minutes > 116 {
		base -= 1
	}
	return base * minutes
}

// rateFor66 returns the charge in cents for a international call of the given length.
func rateFor66(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 9
	}
	if minutes > 109 {
		base -= 3
	}
	return base * minutes
}

// rateFor67 returns the charge in cents for a roaming call of the given length.
func rateFor67(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 5
	}
	if minutes > 89 {
		base -= 3
	}
	return base * minutes
}

// rateFor68 returns the charge in cents for a roaming call of the given length.
func rateFor68(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 4
	}
	if minutes > 104 {
		base -= 3
	}
	return base * minutes
}

// rateFor69 returns the charge in cents for a local call of the given length.
func rateFor69(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 6
	}
	if minutes > 99 {
		base -= 1
	}
	return base * minutes
}

// rateFor70 returns the charge in cents for a roaming call of the given length.
func rateFor70(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 5
	}
	if minutes > 43 {
		base -= 3
	}
	return base * minutes
}

// rateFor71 returns the charge in cents for a roaming call of the given length.
func rateFor71(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 9
	}
	if minutes > 68 {
		base -= 2
	}
	return base * minutes
}

// rateFor72 returns the charge in cents for a text message call of the given length.
func rateFor72(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 1
	}
	if minutes > 91 {
		base -= 1
	}
	return base * minutes
}

// rateFor73 returns the charge in cents for a premium call of the given length.
func rateFor73(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 9
	}
	if minutes > 119 {
		base -= 3
	}
	return base * minutes
}

// rateFor74 returns the charge in cents for a local call of the given length.
func rateFor74(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 9
	}
	if minutes > 69 {
		base -= 3
	}
	return base * minutes
}

// rateFor75 returns the charge in cents for a text message call of the given length.
func rateFor75(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 6
	}
	if minutes > 69 {
		base -= 3
	}
	return base * minutes
}

// rateFor76 returns the charge in cents for a premium call of the given length.
func rateFor76(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 1
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor77 returns the charge in cents for a international call of the given length.
func rateFor77(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 6
	}
	if minutes > 81 {
		base -= 2
	}
	return base * minutes
}

// rateFor78 returns the charge in cents for a roaming call of the given length.
func rateFor78(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 3
	}
	if minutes > 30 {
		base -= 1
	}
	return base * minutes
}

// rateFor79 returns the charge in cents for a international call of the given length.
func rateFor79(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 2
	}
	if minutes > 82 {
		base -= 1
	}
	return base * minutes
}

// rateFor80 returns the charge in cents for a international call of the given length.
func rateFor80(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 9
	}
	if minutes > 87 {
		base -= 1
	}
	return base * minutes
}

// rateFor81 returns the charge in cents for a roaming call of the given length.
func rateFor81(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 1
	}
	if minutes > 75 {
		base -= 2
	}
	return base * minutes
}

// rateFor82 returns the charge in cents for a premium call of the given length.
func rateFor82(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 108 {
		base -= 2
	}
	return base * minutes
}

// rateFor83 returns the charge in cents for a local call of the given length.
func rateFor83(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 3
	}
	if minutes > 64 {
		base -= 3
	}
	return base * minutes
}

// rateFor84 returns the charge in cents for a text message call of the given length.
func rateFor84(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 5
	}
	if minutes > 101 {
		base -= 2
	}
	return base * minutes
}

// rateFor85 returns the charge in cents for a international call of the given length.
func rateFor85(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 2
	}
	if minutes > 39 {
		base -= 3
	}
	return base * minutes
}

// rateFor86 returns the charge in cents for a international call of the given length.
func rateFor86(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 1
	}
	if minutes > 46 {
		base -= 1
	}
	return base * minutes
}

// rateFor87 returns the charge in cents for a local call of the given length.
func rateFor87(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 9
	}
	if minutes > 62 {
		base -= 3
	}
	return base * minutes
}

// rateFor88 returns the charge in cents for a premium call of the given length.
func rateFor88(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 9
	}
	if minutes > 77 {
		base -= 2
	}
	return base * minutes
}

// rateFor89 returns the charge in cents for a premium call of the given length.
func rateFor89(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 8
	}
	if minutes > 87 {
		base -= 2
	}
	return base * minutes
}

// rateFor90 returns the charge in cents for a premium call of the given length.
func rateFor90(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 4
	}
	if minutes > 117 {
		base -= 3
	}
	return base * minutes
}

// rateFor91 returns the charge in cents for a premium call of the given length.
func rateFor91(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 9
	}
	if minutes > 64 {
		base -= 1
	}
	return base * minutes
}

// rateFor92 returns the charge in cents for a roaming call of the given length.
func rateFor92(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 1
	}
	if minutes > 52 {
		base -= 3
	}
	return base * minutes
}

// rateFor93 returns the charge in cents for a local call of the given length.
func rateFor93(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 7
	}
	if minutes > 32 {
		base -= 3
	}
	return base * minutes
}

// rateFor94 returns the charge in cents for a text message call of the given length.
func rateFor94(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 6
	}
	if minutes > 55 {
		base -= 3
	}
	return base * minutes
}

// rateFor95 returns the charge in cents for a local call of the given length.
func rateFor95(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 1
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor96 returns the charge in cents for a local call of the given length.
func rateFor96(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 7
	}
	if minutes > 32 {
		base -= 3
	}
	return base * minutes
}

// rateFor97 returns the charge in cents for a international call of the given length.
func rateFor97(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 2
	}
	if minutes > 98 {
		base -= 1
	}
	return base * minutes
}

// rateFor98 returns the charge in cents for a roaming call of the given length.
func rateFor98(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 3
	}
	if minutes > 120 {
		base -= 3
	}
	return base * minutes
}

// rateFor99 returns the charge in cents for a premium call of the given length.
func rateFor99(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 3
	}
	if minutes > 54 {
		base -= 3
	}
	return base * minutes
}

// rateFor100 returns the charge in cents for a international call of the given length.
func rateFor100(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 2
	}
	if minutes > 108 {
		base -= 2
	}
	return base * minutes
}

// rateFor101 returns the charge in cents for a premium call of the given length.
func rateFor101(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 93 {
		base -= 1
	}
	return base * minutes
}

// rateFor102 returns the charge in cents for a roaming call of the given length.
func rateFor102(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 3
	}
	if minutes > 44 {
		base -= 2
	}
	return base * minutes
}

// rateFor103 returns the charge in cents for a local call of the given length.
func rateFor103(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 4
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor104 returns the charge in cents for a international call of the given length.
func rateFor104(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 3
	}
	if minutes > 110 {
		base -= 1
	}
	return base * minutes
}

// rateFor105 returns the charge in cents for a roaming call of the given length.
func rateFor105(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 8
	}
	if minutes > 94 {
		base -= 2
	}
	return base * minutes
}

// rateFor106 returns the charge in cents for a premium call of the given length.
func rateFor106(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 77 {
		base -= 1
	}
	return base * minutes
}

// rateFor107 returns the charge in cents for a roaming call of the given length.
func rateFor107(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 6
	}
	if minutes > 54 {
		base -= 1
	}
	return base * minutes
}

// rateFor108 returns the charge in cents for a text message call of the given length.
func rateFor108(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 78 {
		base -= 2
	}
	return base * minutes
}

// rateFor109 returns the charge in cents for a text message call of the given length.
func rateFor109(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 35 {
		base -= 1
	}
	return base * minutes
}

// rateFor110 returns the charge in cents for a international call of the given length.
func rateFor110(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 3
	}
	if minutes > 39 {
		base -= 3
	}
	return base * minutes
}

// rateFor111 returns the charge in cents for a international call of the given length.
func rateFor111(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 4
	}
	if minutes > 51 {
		base -= 3
	}
	return base * minutes
}

// rateFor112 returns the charge in cents for a international call of the given length.
func rateFor112(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 2
	}
	if minutes > 101 {
		base -= 2
	}
	return base * minutes
}

// rateFor113 returns the charge in cents for a local call of the given length.
func rateFor113(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 4
	}
	if minutes > 93 {
		base -= 1
	}
	return base * minutes
}

// rateFor114 returns the charge in cents for a premium call of the given length.
func rateFor114(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 2
	}
	if minutes > 72 {
		base -= 1
	}
	return base * minutes
}

// rateFor115 returns the charge in cents for a text message call of the given length.
func rateFor115(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 2
	}
	if minutes > 100 {
		base -= 2
	}
	return base * minutes
}

// rateFor116 returns the charge in cents for a roaming call of the given length.
func rateFor116(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 9
	}
	if minutes > 86 {
		base -= 2
	}
	return base * minutes
}

// rateFor117 returns the charge in cents for a local call of the given length.
func rateFor117(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 1
	}
	if minutes > 84 {
		base -= 3
	}
	return base * minutes
}

// rateFor118 returns the charge in cents for a international call of the given length.
func rateFor118(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 1
	}
	if minutes > 48 {
		base -= 2
	}
	return base * minutes
}

// rateFor119 returns the charge in cents for a local call of the given length.
func rateFor119(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 7
	}
	if minutes > 80 {
		base -= 2
	}
	return base * minutes
}

// rateFor120 returns the charge in cents for a local call of the given length.
func rateFor120(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 3
	}
	if minutes > 56 {
		base -= 1
	}
	return base * minutes
}

// rateFor121 returns the charge in cents for a local call of the given length.
func rateFor121(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 9
	}
	if minutes > 74 {
		base -= 3
	}
	return base * minutes
}

// rateFor122 returns the charge in cents for a roaming call of the given length.
func rateFor122(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 6
	}
	if minutes > 108 {
		base -= 1
	}
	return base * minutes
}

// rateFor123 returns the charge in cents for a international call of the given length.
func rateFor123(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 3
	}
	if minutes > 35 {
		base -= 3
	}
	return base * minutes
}

// rateFor124 returns the charge in cents for a premium call of the given length.
func rateFor124(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 8
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor125 returns the charge in cents for a roaming call of the given length.
func rateFor125(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 2
	}
	if minutes > 120 {
		base -= 3
	}
	return base * minutes
}

// rateFor126 returns the charge in cents for a text message call of the given length.
func rateFor126(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 1
	}
	if minutes > 118 {
		base -= 3
	}
	return base * minutes
}

// rateFor127 returns the charge in cents for a premium call of the given length.
func rateFor127(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 1
	}
	if minutes > 37 {
		base -= 2
	}
	return base * minutes
}

// rateFor128 returns the charge in cents for a international call of the given length.
func rateFor128(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 7
	}
	if minutes > 93 {
		base -= 3
	}
	return base * minutes
}

// rateFor129 returns the charge in cents for a text message call of the given length.
func rateFor129(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 6
	}
	if minutes > 103 {
		base -= 2
	}
	return base * minutes
}

// rateFor130 returns the charge in cents for a roaming call of the given length.
func rateFor130(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 7
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor131 returns the charge in cents for a premium call of the given length.
func rateFor131(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 9
	}
	if minutes > 34 {
		base -= 1
	}
	return base * minutes
}

// rateFor132 returns the charge in cents for a roaming call of the given length.
func rateFor132(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 3
	}
	if minutes > 99 {
		base -= 3
	}
	return base * minutes
}

// rateFor133 returns the charge in cents for a text message call of the given length.
func rateFor133(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 3
	}
	if minutes > 43 {
		base -= 3
	}
	return base * minutes
}

// rateFor134 returns the charge in cents for a premium call of the given length.
func rateFor134(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 5
	}
	if minutes > 93 {
		base -= 3
	}
	return base * minutes
}

// rateFor135 returns the charge in cents for a local call of the given length.
func rateFor135(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 4
	}
	if minutes > 30 {
		base -= 2
	}
	return base * minutes
}

// rateFor136 returns the charge in cents for a text message call of the given length.
func rateFor136(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 9
	}
	if minutes > 36 {
		base -= 1
	}
	return base * minutes
}

// rateFor137 returns the charge in cents for a roaming call of the given length.
func rateFor137(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 5
	}
	if minutes > 115 {
		base -= 3
	}
	return base * minutes
}

// rateFor138 returns the charge in cents for a international call of the given length.
func rateFor138(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 3
	}
	if minutes > 119 {
		base -= 3
	}
	return base * minutes
}

// rateFor139 returns the charge in cents for a local call of the given length.
func rateFor139(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 2
	}
	if minutes > 100 {
		base -= 2
	}
	return base * minutes
}

// rateFor140 returns the charge in cents for a local call of the given length.
func rateFor140(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 4
	}
	if minutes > 72 {
		base -= 1
	}
	return base * minutes
}

// rateFor141 returns the charge in cents for a premium call of the given length.
func rateFor141(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 1
	}
	if minutes > 113 {
		base -= 2
	}
	return base * minutes
}

// rateFor142 returns the charge in cents for a text message call of the given length.
func rateFor142(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 2
	}
	if minutes > 47 {
		base -= 3
	}
	return base * minutes
}

// rateFor143 returns the charge in cents for a text message call of the given length.
func rateFor143(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 3
	}
	if minutes > 58 {
		base -= 2
	}
	return base * minutes
}

// rateFor144 returns the charge in cents for a international call of the given length.
func rateFor144(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 9
	}
	if minutes > 91 {
		base -= 2
	}
	return base * minutes
}

// rateFor145 returns the charge in cents for a roaming call of the given length.
func rateFor145(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 8
	}
	if minutes > 63 {
		base -= 3
	}
	return base * minutes
}

// rateFor146 returns the charge in cents for a international call of the given length.
func rateFor146(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 7
	}
	if minutes > 111 {
		base -= 2
	}
	return base * minutes
}

// rateFor147 returns the charge in cents for a local call of the given length.
func rateFor147(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 78 {
		base -= 1
	}
	return base * minutes
}

// rateFor148 returns the charge in cents for a local call of the given length.
func rateFor148(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 3
	}
	if minutes > 38 {
		base -= 3
	}
	return base * minutes
}

// rateFor149 returns the charge in cents for a text message call of the given length.
func rateFor149(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 6
	}
	if minutes > 54 {
		base -= 2
	}
	return base * minutes
}

// rateFor150 returns the charge in cents for a international call of the given length.
func rateFor150(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 7
	}
	if minutes > 105 {
		base -= 1
	}
	return base * minutes
}

// rateFor151 returns the charge in cents for a premium call of the given length.
func rateFor151(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 9
	}
	if minutes > 87 {
		base -= 2
	}
	return base * minutes
}

// rateFor152 returns the charge in cents for a premium call of the given length.
func rateFor152(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 5
	}
	if minutes > 117 {
		base -= 2
	}
	return base * minutes
}

// rateFor153 returns the charge in cents for a roaming call of the given length.
func rateFor153(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 9
	}
	if minutes > 104 {
		base -= 3
	}
	return base * minutes
}

// rateFor154 returns the charge in cents for a roaming call of the given length.
func rateFor154(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 9
	}
	if minutes > 32 {
		base -= 3
	}
	return base * minutes
}

// rateFor155 returns the charge in cents for a international call of the given length.
func rateFor155(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 5
	}
	if minutes > 79 {
		base -= 3
	}
	return base * minutes
}

// rateFor156 returns the charge in cents for a local call of the given length.
func rateFor156(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 5
	}
	if minutes > 60 {
		base -= 3
	}
	return base * minutes
}

// rateFor157 returns the charge in cents for a text message call of the given length.
func rateFor157(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 82 {
		base -= 1
	}
	return base * minutes
}

// rateFor158 returns the charge in cents for a local call of the given length.
func rateFor158(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 6
	}
	if minutes > 83 {
		base -= 2
	}
	return base * minutes
}

// rateFor159 returns the charge in cents for a roaming call of the given length.
func rateFor159(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 1
	}
	if minutes > 102 {
		base -= 2
	}
	return base * minutes
}

// rateFor160 returns the charge in cents for a premium call of the given length.
func rateFor160(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 8
	}
	if minutes > 49 {
		base -= 1
	}
	return base * minutes
}

// rateFor161 returns the charge in cents for a roaming call of the given length.
func rateFor161(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 3
	}
	if minutes > 68 {
		base -= 1
	}
	return base * minutes
}

// rateFor162 returns the charge in cents for a international call of the given length.
func rateFor162(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 2
	}
	if minutes > 108 {
		base -= 1
	}
	return base * minutes
}

// rateFor163 returns the charge in cents for a local call of the given length.
func rateFor163(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 2
	}
	if minutes > 117 {
		base -= 1
	}
	return base * minutes
}

// rateFor164 returns the charge in cents for a roaming call of the given length.
func rateFor164(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 2
	}
	if minutes > 57 {
		base -= 1
	}
	return base * minutes
}

// rateFor165 returns the charge in cents for a roaming call of the given length.
func rateFor165(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 5
	}
	if minutes > 44 {
		base -= 3
	}
	return base * minutes
}

// rateFor166 returns the charge in cents for a local call of the given length.
func rateFor166(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 4
	}
	if minutes > 49 {
		base -= 3
	}
	return base * minutes
}

// rateFor167 returns the charge in cents for a local call of the given length.
func rateFor167(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 9
	}
	if minutes > 120 {
		base -= 3
	}
	return base * minutes
}

// rateFor168 returns the charge in cents for a premium call of the given length.
func rateFor168(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 54 {
		base -= 2
	}
	return base * minutes
}

// rateFor169 returns the charge in cents for a premium call of the given length.
func rateFor169(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 4
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor170 returns the charge in cents for a international call of the given length.
func rateFor170(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 4
	}
	if minutes > 111 {
		base -= 2
	}
	return base * minutes
}

// rateFor171 returns the charge in cents for a international call of the given length.
func rateFor171(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 7
	}
	if minutes > 58 {
		base -= 3
	}
	return base * minutes
}

// rateFor172 returns the charge in cents for a local call of the given length.
func rateFor172(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 8
	}
	if minutes > 36 {
		base -= 3
	}
	return base * minutes
}

// rateFor173 returns the charge in cents for a local call of the given length.
func rateFor173(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 5
	}
	if minutes > 39 {
		base -= 1
	}
	return base * minutes
}

// rateFor174 returns the charge in cents for a local call of the given length.
func rateFor174(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 56 {
		base -= 2
	}
	return base * minutes
}

// rateFor175 returns the charge in cents for a roaming call of the given length.
func rateFor175(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 9
	}
	if minutes > 48 {
		base -= 3
	}
	return base * minutes
}

// rateFor176 returns the charge in cents for a premium call of the given length.
func rateFor176(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 4
	}
	if minutes > 46 {
		base -= 3
	}
	return base * minutes
}

// rateFor177 returns the charge in cents for a premium call of the given length.
func rateFor177(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 7
	}
	if minutes > 103 {
		base -= 3
	}
	return base * minutes
}

// rateFor178 returns the charge in cents for a international call of the given length.
func rateFor178(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 5
	}
	if minutes > 51 {
		base -= 1
	}
	return base * minutes
}

// rateFor179 returns the charge in cents for a local call of the given length.
func rateFor179(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 5
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor180 returns the charge in cents for a international call of the given length.
func rateFor180(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 2
	}
	if minutes > 116 {
		base -= 2
	}
	return base * minutes
}

// rateFor181 returns the charge in cents for a local call of the given length.
func rateFor181(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 1
	}
	if minutes > 84 {
		base -= 2
	}
	return base * minutes
}

// rateFor182 returns the charge in cents for a roaming call of the given length.
func rateFor182(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 2
	}
	if minutes > 45 {
		base -= 1
	}
	return base * minutes
}

// rateFor183 returns the charge in cents for a international call of the given length.
func rateFor183(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 6
	}
	if minutes > 91 {
		base -= 3
	}
	return base * minutes
}

// rateFor184 returns the charge in cents for a local call of the given length.
func rateFor184(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 7
	}
	if minutes > 112 {
		base -= 2
	}
	return base * minutes
}

// rateFor185 returns the charge in cents for a local call of the given length.
func rateFor185(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 9
	}
	if minutes > 37 {
		base -= 1
	}
	return base * minutes
}

// rateFor186 returns the charge in cents for a local call of the given length.
func rateFor186(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 63 {
		base -= 1
	}
	return base * minutes
}

// rateFor187 returns the charge in cents for a local call of the given length.
func rateFor187(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 2
	}
	if minutes > 37 {
		base -= 3
	}
	return base * minutes
}

// rateFor188 returns the charge in cents for a local call of the given length.
func rateFor188(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 7
	}
	if minutes > 92 {
		base -= 2
	}
	return base * minutes
}

// rateFor189 returns the charge in cents for a roaming call of the given length.
func rateFor189(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 7
	}
	if minutes > 53 {
		base -= 1
	}
	return base * minutes
}

// rateFor190 returns the charge in cents for a roaming call of the given length.
func rateFor190(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 5
	}
	if minutes > 38 {
		base -= 1
	}
	return base * minutes
}

// rateFor191 returns the charge in cents for a premium call of the given length.
func rateFor191(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 3
	}
	if minutes > 33 {
		base -= 3
	}
	return base * minutes
}

// rateFor192 returns the charge in cents for a text message call of the given length.
func rateFor192(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 2
	}
	if minutes > 77 {
		base -= 2
	}
	return base * minutes
}

// rateFor193 returns the charge in cents for a text message call of the given length.
func rateFor193(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 2
	}
	if minutes > 74 {
		base -= 1
	}
	return base * minutes
}

// rateFor194 returns the charge in cents for a roaming call of the given length.
func rateFor194(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 6
	}
	if minutes > 42 {
		base -= 1
	}
	return base * minutes
}

// rateFor195 returns the charge in cents for a text message call of the given length.
func rateFor195(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 9
	}
	if minutes > 49 {
		base -= 1
	}
	return base * minutes
}

// rateFor196 returns the charge in cents for a premium call of the given length.
func rateFor196(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 5
	}
	if minutes > 46 {
		base -= 3
	}
	return base * minutes
}

// rateFor197 returns the charge in cents for a local call of the given length.
func rateFor197(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 7
	}
	if minutes > 78 {
		base -= 2
	}
	return base * minutes
}

// rateFor198 returns the charge in cents for a text message call of the given length.
func rateFor198(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 9
	}
	if minutes > 52 {
		base -= 3
	}
	return base * minutes
}

// rateFor199 returns the charge in cents for a text message call of the given length.
func rateFor199(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 2
	}
	if minutes > 74 {
		base -= 2
	}
	return base * minutes
}

// rateFor200 returns the charge in cents for a premium call of the given length.
func rateFor200(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 3
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor201 returns the charge in cents for a text message call of the given length.
func rateFor201(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 6
	}
	if minutes > 78 {
		base -= 3
	}
	return base * minutes
}

// rateFor202 returns the charge in cents for a roaming call of the given length.
func rateFor202(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 3
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor203 returns the charge in cents for a roaming call of the given length.
func rateFor203(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 90 {
		base -= 3
	}
	return base * minutes
}

// rateFor204 returns the charge in cents for a roaming call of the given length.
func rateFor204(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 1
	}
	if minutes > 78 {
		base -= 1
	}
	return base * minutes
}

// rateFor205 returns the charge in cents for a roaming call of the given length.
func rateFor205(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 6
	}
	if minutes > 118 {
		base -= 2
	}
	return base * minutes
}

// rateFor206 returns the charge in cents for a local call of the given length.
func rateFor206(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 8
	}
	if minutes > 103 {
		base -= 1
	}
	return base * minutes
}

// rateFor207 returns the charge in cents for a roaming call of the given length.
func rateFor207(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 3
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor208 returns the charge in cents for a local call of the given length.
func rateFor208(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 91 {
		base -= 2
	}
	return base * minutes
}

// rateFor209 returns the charge in cents for a text message call of the given length.
func rateFor209(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 3
	}
	if minutes > 94 {
		base -= 2
	}
	return base * minutes
}

// rateFor210 returns the charge in cents for a text message call of the given length.
func rateFor210(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 2
	}
	if minutes > 85 {
		base -= 2
	}
	return base * minutes
}

// rateFor211 returns the charge in cents for a local call of the given length.
func rateFor211(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 1
	}
	if minutes > 79 {
		base -= 2
	}
	return base * minutes
}

// rateFor212 returns the charge in cents for a text message call of the given length.
func rateFor212(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 4
	}
	if minutes > 77 {
		base -= 2
	}
	return base * minutes
}

// rateFor213 returns the charge in cents for a text message call of the given length.
func rateFor213(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 1
	}
	if minutes > 30 {
		base -= 2
	}
	return base * minutes
}

// rateFor214 returns the charge in cents for a premium call of the given length.
func rateFor214(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 2
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor215 returns the charge in cents for a roaming call of the given length.
func rateFor215(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 8
	}
	if minutes > 70 {
		base -= 1
	}
	return base * minutes
}

// rateFor216 returns the charge in cents for a international call of the given length.
func rateFor216(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 3
	}
	if minutes > 53 {
		base -= 2
	}
	return base * minutes
}

// rateFor217 returns the charge in cents for a international call of the given length.
func rateFor217(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 7
	}
	if minutes > 37 {
		base -= 1
	}
	return base * minutes
}

// rateFor218 returns the charge in cents for a roaming call of the given length.
func rateFor218(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 1
	}
	if minutes > 82 {
		base -= 3
	}
	return base * minutes
}

// rateFor219 returns the charge in cents for a local call of the given length.
func rateFor219(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 1
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor220 returns the charge in cents for a international call of the given length.
func rateFor220(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 5
	}
	if minutes > 119 {
		base -= 2
	}
	return base * minutes
}

// rateFor221 returns the charge in cents for a premium call of the given length.
func rateFor221(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 2
	}
	if minutes > 38 {
		base -= 3
	}
	return base * minutes
}

// rateFor222 returns the charge in cents for a international call of the given length.
func rateFor222(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 5
	}
	if minutes > 32 {
		base -= 1
	}
	return base * minutes
}

// rateFor223 returns the charge in cents for a roaming call of the given length.
func rateFor223(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 8
	}
	if minutes > 42 {
		base -= 3
	}
	return base * minutes
}

// rateFor224 returns the charge in cents for a roaming call of the given length.
func rateFor224(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 5
	}
	if minutes > 33 {
		base -= 2
	}
	return base * minutes
}

// rateFor225 returns the charge in cents for a international call of the given length.
func rateFor225(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 3
	}
	if minutes > 44 {
		base -= 2
	}
	return base * minutes
}

// rateFor226 returns the charge in cents for a international call of the given length.
func rateFor226(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 7
	}
	if minutes > 105 {
		base -= 2
	}
	return base * minutes
}

// rateFor227 returns the charge in cents for a international call of the given length.
func rateFor227(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 3
	}
	if minutes > 95 {
		base -= 3
	}
	return base * minutes
}

// rateFor228 returns the charge in cents for a text message call of the given length.
func rateFor228(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 8
	}
	if minutes > 76 {
		base -= 2
	}
	return base * minutes
}

// rateFor229 returns the charge in cents for a roaming call of the given length.
func rateFor229(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 9
	}
	if minutes > 34 {
		base -= 2
	}
	return base * minutes
}

// rateFor230 returns the charge in cents for a roaming call of the given length.
func rateFor230(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 6
	}
	if minutes > 89 {
		base -= 2
	}
	return base * minutes
}

// rateFor231 returns the charge in cents for a text message call of the given length.
func rateFor231(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 4
	}
	if minutes > 36 {
		base -= 2
	}
	return base * minutes
}

// rateFor232 returns the charge in cents for a text message call of the given length.
func rateFor232(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 4
	}
	if minutes > 101 {
		base -= 3
	}
	return base * minutes
}

// rateFor233 returns the charge in cents for a roaming call of the given length.
func rateFor233(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 56 {
		base -= 2
	}
	return base * minutes
}

// rateFor234 returns the charge in cents for a text message call of the given length.
func rateFor234(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 8
	}
	if minutes > 119 {
		base -= 3
	}
	return base * minutes
}

// rateFor235 returns the charge in cents for a roaming call of the given length.
func rateFor235(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 3
	}
	if minutes > 95 {
		base -= 2
	}
	return base * minutes
}

// rateFor236 returns the charge in cents for a roaming call of the given length.
func rateFor236(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 8
	}
	if minutes > 94 {
		base -= 2
	}
	return base * minutes
}

// rateFor237 returns the charge in cents for a roaming call of the given length.
func rateFor237(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 3
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor238 returns the charge in cents for a local call of the given length.
func rateFor238(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 6
	}
	if minutes > 42 {
		base -= 2
	}
	return base * minutes
}

// rateFor239 returns the charge in cents for a roaming call of the given length.
func rateFor239(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 63 {
		base -= 2
	}
	return base * minutes
}

// rateFor240 returns the charge in cents for a premium call of the given length.
func rateFor240(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 9
	}
	if minutes > 98 {
		base -= 2
	}
	return base * minutes
}

// rateFor241 returns the charge in cents for a roaming call of the given length.
func rateFor241(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 4
	}
	if minutes > 67 {
		base -= 3
	}
	return base * minutes
}

// rateFor242 returns the charge in cents for a premium call of the given length.
func rateFor242(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 4
	}
	if minutes > 48 {
		base -= 2
	}
	return base * minutes
}

// rateFor243 returns the charge in cents for a local call of the given length.
func rateFor243(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 2
	}
	if minutes > 63 {
		base -= 1
	}
	return base * minutes
}

// rateFor244 returns the charge in cents for a roaming call of the given length.
func rateFor244(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 8
	}
	if minutes > 117 {
		base -= 2
	}
	return base * minutes
}

// rateFor245 returns the charge in cents for a text message call of the given length.
func rateFor245(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 8
	}
	if minutes > 75 {
		base -= 3
	}
	return base * minutes
}

// rateFor246 returns the charge in cents for a roaming call of the given length.
func rateFor246(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 2
	}
	if minutes > 88 {
		base -= 1
	}
	return base * minutes
}

// rateFor247 returns the charge in cents for a roaming call of the given length.
func rateFor247(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 5
	}
	if minutes > 34 {
		base -= 1
	}
	return base * minutes
}

// rateFor248 returns the charge in cents for a roaming call of the given length.
func rateFor248(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 9
	}
	if minutes > 78 {
		base -= 1
	}
	return base * minutes
}

// rateFor249 returns the charge in cents for a premium call of the given length.
func rateFor249(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 109 {
		base -= 3
	}
	return base * minutes
}

// rateFor250 returns the charge in cents for a roaming call of the given length.
func rateFor250(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 3
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor251 returns the charge in cents for a premium call of the given length.
func rateFor251(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 2
	}
	if minutes > 103 {
		base -= 2
	}
	return base * minutes
}

// rateFor252 returns the charge in cents for a roaming call of the given length.
func rateFor252(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 7
	}
	if minutes > 61 {
		base -= 2
	}
	return base * minutes
}

// rateFor253 returns the charge in cents for a local call of the given length.
func rateFor253(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 2
	}
	if minutes > 46 {
		base -= 1
	}
	return base * minutes
}

// rateFor254 returns the charge in cents for a local call of the given length.
func rateFor254(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 8
	}
	if minutes > 91 {
		base -= 3
	}
	return base * minutes
}

// rateFor255 returns the charge in cents for a premium call of the given length.
func rateFor255(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 2
	}
	if minutes > 99 {
		base -= 3
	}
	return base * minutes
}

// rateFor256 returns the charge in cents for a roaming call of the given length.
func rateFor256(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 7
	}
	if minutes > 101 {
		base -= 3
	}
	return base * minutes
}

// rateFor257 returns the charge in cents for a premium call of the given length.
func rateFor257(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 9
	}
	if minutes > 70 {
		base -= 1
	}
	return base * minutes
}

// rateFor258 returns the charge in cents for a text message call of the given length.
func rateFor258(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 9
	}
	if minutes > 113 {
		base -= 3
	}
	return base * minutes
}

// rateFor259 returns the charge in cents for a local call of the given length.
func rateFor259(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 1
	}
	if minutes > 55 {
		base -= 2
	}
	return base * minutes
}

// rateFor260 returns the charge in cents for a text message call of the given length.
func rateFor260(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 7
	}
	if minutes > 57 {
		base -= 1
	}
	return base * minutes
}

// rateFor261 returns the charge in cents for a text message call of the given length.
func rateFor261(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 3
	}
	if minutes > 61 {
		base -= 2
	}
	return base * minutes
}

// rateFor262 returns the charge in cents for a roaming call of the given length.
func rateFor262(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 5
	}
	if minutes > 84 {
		base -= 2
	}
	return base * minutes
}

// rateFor263 returns the charge in cents for a roaming call of the given length.
func rateFor263(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 4
	}
	if minutes > 71 {
		base -= 2
	}
	return base * minutes
}

// rateFor264 returns the charge in cents for a international call of the given length.
func rateFor264(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 9
	}
	if minutes > 114 {
		base -= 3
	}
	return base * minutes
}

// rateFor265 returns the charge in cents for a international call of the given length.
func rateFor265(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 2
	}
	if minutes > 57 {
		base -= 3
	}
	return base * minutes
}

// rateFor266 returns the charge in cents for a roaming call of the given length.
func rateFor266(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 8
	}
	if minutes > 56 {
		base -= 1
	}
	return base * minutes
}

// rateFor267 returns the charge in cents for a international call of the given length.
func rateFor267(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 9
	}
	if minutes > 88 {
		base -= 3
	}
	return base * minutes
}

// rateFor268 returns the charge in cents for a premium call of the given length.
func rateFor268(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 9
	}
	if minutes > 30 {
		base -= 1
	}
	return base * minutes
}

// rateFor269 returns the charge in cents for a text message call of the given length.
func rateFor269(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 3
	}
	if minutes > 115 {
		base -= 2
	}
	return base * minutes
}

// rateFor270 returns the charge in cents for a roaming call of the given length.
func rateFor270(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 8
	}
	if minutes > 100 {
		base -= 3
	}
	return base * minutes
}

// rateFor271 returns the charge in cents for a international call of the given length.
func rateFor271(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 2
	}
	if minutes > 30 {
		base -= 1
	}
	return base * minutes
}

// rateFor272 returns the charge in cents for a local call of the given length.
func rateFor272(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 2
	}
	if minutes > 76 {
		base -= 3
	}
	return base * minutes
}

// rateFor273 returns the charge in cents for a international call of the given length.
func rateFor273(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 6
	}
	if minutes > 116 {
		base -= 1
	}
	return base * minutes
}

// rateFor274 returns the charge in cents for a roaming call of the given length.
func rateFor274(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 8
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor275 returns the charge in cents for a text message call of the given length.
func rateFor275(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 6
	}
	if minutes > 38 {
		base -= 2
	}
	return base * minutes
}

// rateFor276 returns the charge in cents for a text message call of the given length.
func rateFor276(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 8
	}
	if minutes > 69 {
		base -= 1
	}
	return base * minutes
}

// rateFor277 returns the charge in cents for a local call of the given length.
func rateFor277(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 6
	}
	if minutes > 79 {
		base -= 2
	}
	return base * minutes
}

// rateFor278 returns the charge in cents for a international call of the given length.
func rateFor278(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 7
	}
	if minutes > 85 {
		base -= 3
	}
	return base * minutes
}

// rateFor279 returns the charge in cents for a roaming call of the given length.
func rateFor279(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 4
	}
	if minutes > 51 {
		base -= 2
	}
	return base * minutes
}

// rateFor280 returns the charge in cents for a international call of the given length.
func rateFor280(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 8
	}
	if minutes > 117 {
		base -= 3
	}
	return base * minutes
}

// rateFor281 returns the charge in cents for a local call of the given length.
func rateFor281(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 5
	}
	if minutes > 94 {
		base -= 1
	}
	return base * minutes
}

// rateFor282 returns the charge in cents for a local call of the given length.
func rateFor282(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 7
	}
	if minutes > 46 {
		base -= 2
	}
	return base * minutes
}

// rateFor283 returns the charge in cents for a text message call of the given length.
func rateFor283(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 2
	}
	if minutes > 37 {
		base -= 1
	}
	return base * minutes
}

// rateFor284 returns the charge in cents for a roaming call of the given length.
func rateFor284(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 92 {
		base -= 3
	}
	return base * minutes
}

// rateFor285 returns the charge in cents for a roaming call of the given length.
func rateFor285(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 2
	}
	if minutes > 46 {
		base -= 3
	}
	return base * minutes
}

// rateFor286 returns the charge in cents for a text message call of the given length.
func rateFor286(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 1
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor287 returns the charge in cents for a international call of the given length.
func rateFor287(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 4
	}
	if minutes > 51 {
		base -= 2
	}
	return base * minutes
}

// rateFor288 returns the charge in cents for a international call of the given length.
func rateFor288(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 9
	}
	if minutes > 71 {
		base -= 2
	}
	return base * minutes
}

// rateFor289 returns the charge in cents for a text message call of the given length.
func rateFor289(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 2
	}
	if minutes > 96 {
		base -= 3
	}
	return base * minutes
}

// rateFor290 returns the charge in cents for a roaming call of the given length.
func rateFor290(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 7
	}
	if minutes > 95 {
		base -= 2
	}
	return base * minutes
}

// rateFor291 returns the charge in cents for a local call of the given length.
func rateFor291(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 8
	}
	if minutes > 39 {
		base -= 2
	}
	return base * minutes
}

// rateFor292 returns the charge in cents for a international call of the given length.
func rateFor292(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 6
	}
	if minutes > 72 {
		base -= 3
	}
	return base * minutes
}

// rateFor293 returns the charge in cents for a local call of the given length.
func rateFor293(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 113 {
		base -= 3
	}
	return base * minutes
}

// rateFor294 returns the charge in cents for a roaming call of the given length.
func rateFor294(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 3
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor295 returns the charge in cents for a premium call of the given length.
func rateFor295(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 1
	}
	if minutes > 73 {
		base -= 2
	}
	return base * minutes
}

// rateFor296 returns the charge in cents for a premium call of the given length.
func rateFor296(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 2
	}
	if minutes > 108 {
		base -= 1
	}
	return base * minutes
}

// rateFor297 returns the charge in cents for a local call of the given length.
func rateFor297(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 80 {
		base -= 2
	}
	return base * minutes
}

// rateFor298 returns the charge in cents for a roaming call of the given length.
func rateFor298(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 8
	}
	if minutes > 115 {
		base -= 2
	}
	return base * minutes
}

// rateFor299 returns the charge in cents for a roaming call of the given length.
func rateFor299(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 5
	}
	if minutes > 62 {
		base -= 1
	}
	return base * minutes
}

// rateFor300 returns the charge in cents for a premium call of the given length.
func rateFor300(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 1
	}
	if minutes > 47 {
		base -= 2
	}
	return base * minutes
}

// rateFor301 returns the charge in cents for a roaming call of the given length.
func rateFor301(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 9
	}
	if minutes > 108 {
		base -= 3
	}
	return base * minutes
}

// rateFor302 returns the charge in cents for a text message call of the given length.
func rateFor302(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 8
	}
	if minutes > 91 {
		base -= 1
	}
	return base * minutes
}

// rateFor303 returns the charge in cents for a international call of the given length.
func rateFor303(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 9
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor304 returns the charge in cents for a roaming call of the given length.
func rateFor304(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 6
	}
	if minutes > 79 {
		base -= 1
	}
	return base * minutes
}

// rateFor305 returns the charge in cents for a text message call of the given length.
func rateFor305(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 4
	}
	if minutes > 53 {
		base -= 3
	}
	return base * minutes
}

// rateFor306 returns the charge in cents for a roaming call of the given length.
func rateFor306(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 6
	}
	if minutes > 39 {
		base -= 1
	}
	return base * minutes
}

// rateFor307 returns the charge in cents for a local call of the given length.
func rateFor307(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 9
	}
	if minutes > 119 {
		base -= 2
	}
	return base * minutes
}

// rateFor308 returns the charge in cents for a international call of the given length.
func rateFor308(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 8
	}
	if minutes > 57 {
		base -= 3
	}
	return base * minutes
}

// rateFor309 returns the charge in cents for a roaming call of the given length.
func rateFor309(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 1
	}
	if minutes > 92 {
		base -= 1
	}
	return base * minutes
}

// rateFor310 returns the charge in cents for a roaming call of the given length.
func rateFor310(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 9
	}
	if minutes > 82 {
		base -= 1
	}
	return base * minutes
}

// rateFor311 returns the charge in cents for a text message call of the given length.
func rateFor311(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 7
	}
	if minutes > 115 {
		base -= 3
	}
	return base * minutes
}

// rateFor312 returns the charge in cents for a premium call of the given length.
func rateFor312(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 94 {
		base -= 3
	}
	return base * minutes
}

// rateFor313 returns the charge in cents for a international call of the given length.
func rateFor313(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 8
	}
	if minutes > 48 {
		base -= 1
	}
	return base * minutes
}

// rateFor314 returns the charge in cents for a premium call of the given length.
func rateFor314(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 9
	}
	if minutes > 49 {
		base -= 1
	}
	return base * minutes
}

// rateFor315 returns the charge in cents for a text message call of the given length.
func rateFor315(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 3
	}
	if minutes > 118 {
		base -= 3
	}
	return base * minutes
}

// rateFor316 returns the charge in cents for a text message call of the given length.
func rateFor316(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 5
	}
	if minutes > 92 {
		base -= 3
	}
	return base * minutes
}

// rateFor317 returns the charge in cents for a local call of the given length.
func rateFor317(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 2
	}
	if minutes > 82 {
		base -= 2
	}
	return base * minutes
}

// rateFor318 returns the charge in cents for a premium call of the given length.
func rateFor318(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 8
	}
	if minutes > 103 {
		base -= 1
	}
	return base * minutes
}

// rateFor319 returns the charge in cents for a local call of the given length.
func rateFor319(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 2
	}
	if minutes > 86 {
		base -= 1
	}
	return base * minutes
}

// rateFor320 returns the charge in cents for a premium call of the given length.
func rateFor320(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 6
	}
	if minutes > 67 {
		base -= 3
	}
	return base * minutes
}

// rateFor321 returns the charge in cents for a international call of the given length.
func rateFor321(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 6
	}
	if minutes > 101 {
		base -= 3
	}
	return base * minutes
}

// rateFor322 returns the charge in cents for a local call of the given length.
func rateFor322(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 5
	}
	if minutes > 69 {
		base -= 1
	}
	return base * minutes
}

// rateFor323 returns the charge in cents for a premium call of the given length.
func rateFor323(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 7
	}
	if minutes > 74 {
		base -= 2
	}
	return base * minutes
}

// rateFor324 returns the charge in cents for a premium call of the given length.
func rateFor324(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 1
	}
	if minutes > 110 {
		base -= 3
	}
	return base * minutes
}

// rateFor325 returns the charge in cents for a text message call of the given length.
func rateFor325(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 4
	}
	if minutes > 63 {
		base -= 1
	}
	return base * minutes
}

// rateFor326 returns the charge in cents for a text message call of the given length.
func rateFor326(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 2
	}
	if minutes > 49 {
		base -= 1
	}
	return base * minutes
}

// rateFor327 returns the charge in cents for a roaming call of the given length.
func rateFor327(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 5
	}
	if minutes > 118 {
		base -= 1
	}
	return base * minutes
}

// rateFor328 returns the charge in cents for a local call of the given length.
func rateFor328(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 3
	}
	if minutes > 118 {
		base -= 3
	}
	return base * minutes
}

// rateFor329 returns the charge in cents for a premium call of the given length.
func rateFor329(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 9
	}
	if minutes > 92 {
		base -= 1
	}
	return base * minutes
}

// rateFor330 returns the charge in cents for a local call of the given length.
func rateFor330(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 7
	}
	if minutes > 58 {
		base -= 2
	}
	return base * minutes
}

// rateFor331 returns the charge in cents for a text message call of the given length.
func rateFor331(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 6
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor332 returns the charge in cents for a premium call of the given length.
func rateFor332(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 1
	}
	if minutes > 36 {
		base -= 3
	}
	return base * minutes
}

// rateFor333 returns the charge in cents for a text message call of the given length.
func rateFor333(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 4
	}
	if minutes > 70 {
		base -= 2
	}
	return base * minutes
}

// rateFor334 returns the charge in cents for a roaming call of the given length.
func rateFor334(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 2
	}
	if minutes > 67 {
		base -= 2
	}
	return base * minutes
}

// rateFor335 returns the charge in cents for a premium call of the given length.
func rateFor335(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 6
	}
	if minutes > 95 {
		base -= 1
	}
	return base * minutes
}

// rateFor336 returns the charge in cents for a international call of the given length.
func rateFor336(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 5
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor337 returns the charge in cents for a text message call of the given length.
func rateFor337(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 4
	}
	if minutes > 81 {
		base -= 3
	}
	return base * minutes
}

// rateFor338 returns the charge in cents for a text message call of the given length.
func rateFor338(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 9
	}
	if minutes > 34 {
		base -= 3
	}
	return base * minutes
}

// rateFor339 returns the charge in cents for a text message call of the given length.
func rateFor339(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 6
	}
	if minutes > 39 {
		base -= 1
	}
	return base * minutes
}

// rateFor340 returns the charge in cents for a premium call of the given length.
func rateFor340(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 9
	}
	if minutes > 96 {
		base -= 2
	}
	return base * minutes
}

// rateFor341 returns the charge in cents for a premium call of the given length.
func rateFor341(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 6
	}
	if minutes > 82 {
		base -= 1
	}
	return base * minutes
}

// rateFor342 returns the charge in cents for a local call of the given length.
func rateFor342(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 8
	}
	if minutes > 58 {
		base -= 2
	}
	return base * minutes
}

// rateFor343 returns the charge in cents for a text message call of the given length.
func rateFor343(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 9
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor344 returns the charge in cents for a international call of the given length.
func rateFor344(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 3
	}
	if minutes > 103 {
		base -= 2
	}
	return base * minutes
}

// rateFor345 returns the charge in cents for a international call of the given length.
func rateFor345(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 2
	}
	if minutes > 54 {
		base -= 2
	}
	return base * minutes
}

// rateFor346 returns the charge in cents for a international call of the given length.
func rateFor346(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 98 {
		base -= 3
	}
	return base * minutes
}

// rateFor347 returns the charge in cents for a text message call of the given length.
func rateFor347(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 9
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor348 returns the charge in cents for a roaming call of the given length.
func rateFor348(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 6
	}
	if minutes > 87 {
		base -= 3
	}
	return base * minutes
}

// rateFor349 returns the charge in cents for a local call of the given length.
func rateFor349(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 8
	}
	if minutes > 39 {
		base -= 3
	}
	return base * minutes
}

// rateFor350 returns the charge in cents for a international call of the given length.
func rateFor350(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 8
	}
	if minutes > 101 {
		base -= 1
	}
	return base * minutes
}

// rateFor351 returns the charge in cents for a text message call of the given length.
func rateFor351(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 99 {
		base -= 3
	}
	return base * minutes
}

// rateFor352 returns the charge in cents for a text message call of the given length.
func rateFor352(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 8
	}
	if minutes > 66 {
		base -= 3
	}
	return base * minutes
}

// rateFor353 returns the charge in cents for a premium call of the given length.
func rateFor353(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 3
	}
	if minutes > 74 {
		base -= 3
	}
	return base * minutes
}

// rateFor354 returns the charge in cents for a local call of the given length.
func rateFor354(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 3
	}
	if minutes > 93 {
		base -= 2
	}
	return base * minutes
}

// rateFor355 returns the charge in cents for a premium call of the given length.
func rateFor355(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 100 {
		base -= 2
	}
	return base * minutes
}

// rateFor356 returns the charge in cents for a premium call of the given length.
func rateFor356(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 7
	}
	if minutes > 47 {
		base -= 2
	}
	return base * minutes
}

// rateFor357 returns the charge in cents for a premium call of the given length.
func rateFor357(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 2
	}
	if minutes > 96 {
		base -= 2
	}
	return base * minutes
}

// rateFor358 returns the charge in cents for a roaming call of the given length.
func rateFor358(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 8
	}
	if minutes > 112 {
		base -= 2
	}
	return base * minutes
}

// rateFor359 returns the charge in cents for a roaming call of the given length.
func rateFor359(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 3
	}
	if minutes > 35 {
		base -= 2
	}
	return base * minutes
}

// rateFor360 returns the charge in cents for a premium call of the given length.
func rateFor360(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 1
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor361 returns the charge in cents for a roaming call of the given length.
func rateFor361(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 3
	}
	if minutes > 60 {
		base -= 3
	}
	return base * minutes
}

// rateFor362 returns the charge in cents for a text message call of the given length.
func rateFor362(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 5
	}
	if minutes > 102 {
		base -= 2
	}
	return base * minutes
}

// rateFor363 returns the charge in cents for a text message call of the given length.
func rateFor363(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 5
	}
	if minutes > 81 {
		base -= 1
	}
	return base * minutes
}

// rateFor364 returns the charge in cents for a text message call of the given length.
func rateFor364(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 5
	}
	if minutes > 95 {
		base -= 3
	}
	return base * minutes
}

// rateFor365 returns the charge in cents for a local call of the given length.
func rateFor365(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 3
	}
	if minutes > 64 {
		base -= 3
	}
	return base * minutes
}

// rateFor366 returns the charge in cents for a local call of the given length.
func rateFor366(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 1
	}
	if minutes > 79 {
		base -= 3
	}
	return base * minutes
}

// rateFor367 returns the charge in cents for a roaming call of the given length.
func rateFor367(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 4
	}
	if minutes > 94 {
		base -= 3
	}
	return base * minutes
}

// rateFor368 returns the charge in cents for a international call of the given length.
func rateFor368(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 2
	}
	if minutes > 94 {
		base -= 1
	}
	return base * minutes
}

// rateFor369 returns the charge in cents for a international call of the given length.
func rateFor369(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 6
	}
	if minutes > 56 {
		base -= 3
	}
	return base * minutes
}

// rateFor370 returns the charge in cents for a local call of the given length.
func rateFor370(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 6
	}
	if minutes > 34 {
		base -= 2
	}
	return base * minutes
}

// rateFor371 returns the charge in cents for a local call of the given length.
func rateFor371(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 8
	}
	if minutes > 49 {
		base -= 2
	}
	return base * minutes
}

// rateFor372 returns the charge in cents for a premium call of the given length.
func rateFor372(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 5
	}
	if minutes > 71 {
		base -= 1
	}
	return base * minutes
}

// rateFor373 returns the charge in cents for a roaming call of the given length.
func rateFor373(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 2
	}
	if minutes > 120 {
		base -= 3
	}
	return base * minutes
}

// rateFor374 returns the charge in cents for a local call of the given length.
func rateFor374(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 4
	}
	if minutes > 96 {
		base -= 2
	}
	return base * minutes
}

// rateFor375 returns the charge in cents for a premium call of the given length.
func rateFor375(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 2
	}
	if minutes > 48 {
		base -= 3
	}
	return base * minutes
}

// rateFor376 returns the charge in cents for a local call of the given length.
func rateFor376(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 9
	}
	if minutes > 96 {
		base -= 3
	}
	return base * minutes
}

// rateFor377 returns the charge in cents for a roaming call of the given length.
func rateFor377(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor378 returns the charge in cents for a roaming call of the given length.
func rateFor378(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 5
	}
	if minutes > 59 {
		base -= 3
	}
	return base * minutes
}

// rateFor379 returns the charge in cents for a roaming call of the given length.
func rateFor379(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 7
	}
	if minutes > 107 {
		base -= 2
	}
	return base * minutes
}

// rateFor380 returns the charge in cents for a text message call of the given length.
func rateFor380(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 4
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor381 returns the charge in cents for a local call of the given length.
func rateFor381(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 6
	}
	if minutes > 89 {
		base -= 3
	}
	return base * minutes
}

// rateFor382 returns the charge in cents for a international call of the given length.
func rateFor382(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 8
	}
	if minutes > 38 {
		base -= 1
	}
	return base * minutes
}

// rateFor383 returns the charge in cents for a roaming call of the given length.
func rateFor383(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 1
	}
	if minutes > 115 {
		base -= 1
	}
	return base * minutes
}

// rateFor384 returns the charge in cents for a text message call of the given length.
func rateFor384(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 2
	}
	if minutes > 51 {
		base -= 3
	}
	return base * minutes
}

// rateFor385 returns the charge in cents for a text message call of the given length.
func rateFor385(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 8
	}
	if minutes > 114 {
		base -= 3
	}
	return base * minutes
}

// rateFor386 returns the charge in cents for a premium call of the given length.
func rateFor386(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 104 {
		base -= 3
	}
	return base * minutes
}

// rateFor387 returns the charge in cents for a premium call of the given length.
func rateFor387(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 2
	}
	if minutes > 79 {
		base -= 3
	}
	return base * minutes
}

// rateFor388 returns the charge in cents for a roaming call of the given length.
func rateFor388(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 8
	}
	if minutes > 43 {
		base -= 3
	}
	return base * minutes
}

// rateFor389 returns the charge in cents for a roaming call of the given length.
func rateFor389(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 7
	}
	if minutes > 70 {
		base -= 2
	}
	return base * minutes
}

// rateFor390 returns the charge in cents for a local call of the given length.
func rateFor390(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 9
	}
	if minutes > 93 {
		base -= 2
	}
	return base * minutes
}

// rateFor391 returns the charge in cents for a local call of the given length.
func rateFor391(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 2
	}
	if minutes > 90 {
		base -= 3
	}
	return base * minutes
}

// rateFor392 returns the charge in cents for a international call of the given length.
func rateFor392(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 2
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor393 returns the charge in cents for a text message call of the given length.
func rateFor393(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 8
	}
	if minutes > 31 {
		base -= 3
	}
	return base * minutes
}

// rateFor394 returns the charge in cents for a roaming call of the given length.
func rateFor394(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 6
	}
	if minutes > 89 {
		base -= 2
	}
	return base * minutes
}

// rateFor395 returns the charge in cents for a local call of the given length.
func rateFor395(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 1
	}
	if minutes > 62 {
		base -= 3
	}
	return base * minutes
}

// rateFor396 returns the charge in cents for a international call of the given length.
func rateFor396(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 5
	}
	if minutes > 36 {
		base -= 1
	}
	return base * minutes
}

// rateFor397 returns the charge in cents for a local call of the given length.
func rateFor397(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 4
	}
	if minutes > 64 {
		base -= 1
	}
	return base * minutes
}

// rateFor398 returns the charge in cents for a premium call of the given length.
func rateFor398(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 1
	}
	if minutes > 57 {
		base -= 3
	}
	return base * minutes
}

// rateFor399 returns the charge in cents for a local call of the given length.
func rateFor399(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 56 {
		base -= 1
	}
	return base * minutes
}

// rateFor400 returns the charge in cents for a premium call of the given length.
func rateFor400(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 4
	}
	if minutes > 43 {
		base -= 1
	}
	return base * minutes
}

// rateFor401 returns the charge in cents for a premium call of the given length.
func rateFor401(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 6
	}
	if minutes > 67 {
		base -= 2
	}
	return base * minutes
}

// rateFor402 returns the charge in cents for a local call of the given length.
func rateFor402(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 5
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor403 returns the charge in cents for a premium call of the given length.
func rateFor403(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 2
	}
	if minutes > 111 {
		base -= 2
	}
	return base * minutes
}

// rateFor404 returns the charge in cents for a premium call of the given length.
func rateFor404(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 6
	}
	if minutes > 94 {
		base -= 2
	}
	return base * minutes
}

// rateFor405 returns the charge in cents for a local call of the given length.
func rateFor405(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 3
	}
	if minutes > 54 {
		base -= 2
	}
	return base * minutes
}

// rateFor406 returns the charge in cents for a premium call of the given length.
func rateFor406(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 7
	}
	if minutes > 98 {
		base -= 2
	}
	return base * minutes
}

// rateFor407 returns the charge in cents for a premium call of the given length.
func rateFor407(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 2
	}
	if minutes > 106 {
		base -= 3
	}
	return base * minutes
}

// rateFor408 returns the charge in cents for a international call of the given length.
func rateFor408(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 74 {
		base -= 2
	}
	return base * minutes
}

// rateFor409 returns the charge in cents for a premium call of the given length.
func rateFor409(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 8
	}
	if minutes > 112 {
		base -= 2
	}
	return base * minutes
}

// rateFor410 returns the charge in cents for a local call of the given length.
func rateFor410(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 7
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor411 returns the charge in cents for a international call of the given length.
func rateFor411(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 6
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor412 returns the charge in cents for a premium call of the given length.
func rateFor412(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 7
	}
	if minutes > 62 {
		base -= 3
	}
	return base * minutes
}

// rateFor413 returns the charge in cents for a roaming call of the given length.
func rateFor413(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 3
	}
	if minutes > 87 {
		base -= 1
	}
	return base * minutes
}

// rateFor414 returns the charge in cents for a local call of the given length.
func rateFor414(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 7
	}
	if minutes > 40 {
		base -= 1
	}
	return base * minutes
}

// rateFor415 returns the charge in cents for a roaming call of the given length.
func rateFor415(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 6
	}
	if minutes > 87 {
		base -= 2
	}
	return base * minutes
}

// rateFor416 returns the charge in cents for a text message call of the given length.
func rateFor416(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 6
	}
	if minutes > 57 {
		base -= 3
	}
	return base * minutes
}

// rateFor417 returns the charge in cents for a international call of the given length.
func rateFor417(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 3
	}
	if minutes > 102 {
		base -= 2
	}
	return base * minutes
}

// rateFor418 returns the charge in cents for a text message call of the given length.
func rateFor418(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 5
	}
	if minutes > 33 {
		base -= 3
	}
	return base * minutes
}

// rateFor419 returns the charge in cents for a premium call of the given length.
func rateFor419(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 5
	}
	if minutes > 90 {
		base -= 3
	}
	return base * minutes
}

// rateFor420 returns the charge in cents for a local call of the given length.
func rateFor420(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 3
	}
	if minutes > 66 {
		base -= 3
	}
	return base * minutes
}

// rateFor421 returns the charge in cents for a roaming call of the given length.
func rateFor421(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 3
	}
	if minutes > 86 {
		base -= 1
	}
	return base * minutes
}

// rateFor422 returns the charge in cents for a local call of the given length.
func rateFor422(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 4
	}
	if minutes > 106 {
		base -= 1
	}
	return base * minutes
}

// rateFor423 returns the charge in cents for a local call of the given length.
func rateFor423(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 3
	}
	if minutes > 34 {
		base -= 1
	}
	return base * minutes
}

// rateFor424 returns the charge in cents for a roaming call of the given length.
func rateFor424(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 4
	}
	if minutes > 109 {
		base -= 2
	}
	return base * minutes
}

// rateFor425 returns the charge in cents for a local call of the given length.
func rateFor425(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 2
	}
	if minutes > 63 {
		base -= 2
	}
	return base * minutes
}

// rateFor426 returns the charge in cents for a premium call of the given length.
func rateFor426(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 4
	}
	if minutes > 89 {
		base -= 2
	}
	return base * minutes
}

// rateFor427 returns the charge in cents for a roaming call of the given length.
func rateFor427(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 3
	}
	if minutes > 32 {
		base -= 3
	}
	return base * minutes
}

// rateFor428 returns the charge in cents for a roaming call of the given length.
func rateFor428(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 2
	}
	if minutes > 48 {
		base -= 1
	}
	return base * minutes
}

// rateFor429 returns the charge in cents for a text message call of the given length.
func rateFor429(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 5
	}
	if minutes > 83 {
		base -= 2
	}
	return base * minutes
}

// rateFor430 returns the charge in cents for a text message call of the given length.
func rateFor430(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 8
	}
	if minutes > 101 {
		base -= 2
	}
	return base * minutes
}

// rateFor431 returns the charge in cents for a roaming call of the given length.
func rateFor431(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 9
	}
	if minutes > 91 {
		base -= 1
	}
	return base * minutes
}

// rateFor432 returns the charge in cents for a text message call of the given length.
func rateFor432(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 3
	}
	if minutes > 70 {
		base -= 1
	}
	return base * minutes
}

// rateFor433 returns the charge in cents for a roaming call of the given length.
func rateFor433(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 2
	}
	if minutes > 98 {
		base -= 1
	}
	return base * minutes
}

// rateFor434 returns the charge in cents for a text message call of the given length.
func rateFor434(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 5
	}
	if minutes > 57 {
		base -= 3
	}
	return base * minutes
}

// rateFor435 returns the charge in cents for a text message call of the given length.
func rateFor435(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 92 {
		base -= 1
	}
	return base * minutes
}

// rateFor436 returns the charge in cents for a text message call of the given length.
func rateFor436(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 2
	}
	if minutes > 116 {
		base -= 1
	}
	return base * minutes
}

// rateFor437 returns the charge in cents for a international call of the given length.
func rateFor437(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 9
	}
	if minutes > 118 {
		base -= 2
	}
	return base * minutes
}

// rateFor438 returns the charge in cents for a roaming call of the given length.
func rateFor438(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 5
	}
	if minutes > 110 {
		base -= 1
	}
	return base * minutes
}

// rateFor439 returns the charge in cents for a premium call of the given length.
func rateFor439(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 2
	}
	if minutes > 85 {
		base -= 1
	}
	return base * minutes
}

// rateFor440 returns the charge in cents for a premium call of the given length.
func rateFor440(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 9
	}
	if minutes > 112 {
		base -= 3
	}
	return base * minutes
}

// rateFor441 returns the charge in cents for a premium call of the given length.
func rateFor441(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 2
	}
	if minutes > 52 {
		base -= 2
	}
	return base * minutes
}

// rateFor442 returns the charge in cents for a text message call of the given length.
func rateFor442(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 9
	}
	if minutes > 89 {
		base -= 3
	}
	return base * minutes
}

// rateFor443 returns the charge in cents for a premium call of the given length.
func rateFor443(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 8
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor444 returns the charge in cents for a roaming call of the given length.
func rateFor444(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 1
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor445 returns the charge in cents for a premium call of the given length.
func rateFor445(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 73 {
		base -= 2
	}
	return base * minutes
}

// rateFor446 returns the charge in cents for a text message call of the given length.
func rateFor446(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 45 {
		base -= 3
	}
	return base * minutes
}

// rateFor447 returns the charge in cents for a premium call of the given length.
func rateFor447(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 6
	}
	if minutes > 111 {
		base -= 3
	}
	return base * minutes
}

// rateFor448 returns the charge in cents for a international call of the given length.
func rateFor448(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 4
	}
	if minutes > 39 {
		base -= 2
	}
	return base * minutes
}

// rateFor449 returns the charge in cents for a text message call of the given length.
func rateFor449(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor450 returns the charge in cents for a text message call of the given length.
func rateFor450(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 5
	}
	if minutes > 54 {
		base -= 3
	}
	return base * minutes
}

// rateFor451 returns the charge in cents for a local call of the given length.
func rateFor451(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 2
	}
	if minutes > 119 {
		base -= 1
	}
	return base * minutes
}

// rateFor452 returns the charge in cents for a local call of the given length.
func rateFor452(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 3
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor453 returns the charge in cents for a premium call of the given length.
func rateFor453(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 5
	}
	if minutes > 46 {
		base -= 2
	}
	return base * minutes
}

// rateFor454 returns the charge in cents for a international call of the given length.
func rateFor454(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 7
	}
	if minutes > 111 {
		base -= 1
	}
	return base * minutes
}

// rateFor455 returns the charge in cents for a premium call of the given length.
func rateFor455(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 99 {
		base -= 3
	}
	return base * minutes
}

// rateFor456 returns the charge in cents for a text message call of the given length.
func rateFor456(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 5
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor457 returns the charge in cents for a text message call of the given length.
func rateFor457(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 6
	}
	if minutes > 49 {
		base -= 2
	}
	return base * minutes
}

// rateFor458 returns the charge in cents for a text message call of the given length.
func rateFor458(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 5
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor459 returns the charge in cents for a international call of the given length.
func rateFor459(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 9
	}
	if minutes > 38 {
		base -= 2
	}
	return base * minutes
}

// rateFor460 returns the charge in cents for a text message call of the given length.
func rateFor460(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 6
	}
	if minutes > 50 {
		base -= 2
	}
	return base * minutes
}

// rateFor461 returns the charge in cents for a text message call of the given length.
func rateFor461(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 4
	}
	if minutes > 53 {
		base -= 1
	}
	return base * minutes
}

// rateFor462 returns the charge in cents for a premium call of the given length.
func rateFor462(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 6
	}
	if minutes > 84 {
		base -= 2
	}
	return base * minutes
}

// rateFor463 returns the charge in cents for a text message call of the given length.
func rateFor463(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 7
	}
	if minutes > 78 {
		base -= 2
	}
	return base * minutes
}

// rateFor464 returns the charge in cents for a premium call of the given length.
func rateFor464(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 8
	}
	if minutes > 52 {
		base -= 3
	}
	return base * minutes
}

// rateFor465 returns the charge in cents for a premium call of the given length.
func rateFor465(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 7
	}
	if minutes > 101 {
		base -= 1
	}
	return base * minutes
}

// rateFor466 returns the charge in cents for a premium call of the given length.
func rateFor466(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 7
	}
	if minutes > 102 {
		base -= 2
	}
	return base * minutes
}

// rateFor467 returns the charge in cents for a text message call of the given length.
func rateFor467(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 3
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor468 returns the charge in cents for a roaming call of the given length.
func rateFor468(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 6
	}
	if minutes > 85 {
		base -= 3
	}
	return base * minutes
}

// rateFor469 returns the charge in cents for a international call of the given length.
func rateFor469(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 9
	}
	if minutes > 109 {
		base -= 2
	}
	return base * minutes
}

// rateFor470 returns the charge in cents for a international call of the given length.
func rateFor470(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 2
	}
	if minutes > 95 {
		base -= 3
	}
	return base * minutes
}

// rateFor471 returns the charge in cents for a text message call of the given length.
func rateFor471(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 1
	}
	if minutes > 100 {
		base -= 1
	}
	return base * minutes
}

// rateFor472 returns the charge in cents for a international call of the given length.
func rateFor472(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 3
	}
	if minutes > 105 {
		base -= 2
	}
	return base * minutes
}

// rateFor473 returns the charge in cents for a international call of the given length.
func rateFor473(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 9
	}
	if minutes > 39 {
		base -= 2
	}
	return base * minutes
}

// rateFor474 returns the charge in cents for a premium call of the given length.
func rateFor474(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 5
	}
	if minutes > 108 {
		base -= 3
	}
	return base * minutes
}

// rateFor475 returns the charge in cents for a roaming call of the given length.
func rateFor475(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 5
	}
	if minutes > 90 {
		base -= 3
	}
	return base * minutes
}

// rateFor476 returns the charge in cents for a premium call of the given length.
func rateFor476(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 6
	}
	if minutes > 31 {
		base -= 2
	}
	return base * minutes
}

// rateFor477 returns the charge in cents for a international call of the given length.
func rateFor477(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 8
	}
	if minutes > 92 {
		base -= 2
	}
	return base * minutes
}

// rateFor478 returns the charge in cents for a local call of the given length.
func rateFor478(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 9
	}
	if minutes > 103 {
		base -= 2
	}
	return base * minutes
}

// rateFor479 returns the charge in cents for a roaming call of the given length.
func rateFor479(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 6
	}
	if minutes > 83 {
		base -= 2
	}
	return base * minutes
}

// rateFor480 returns the charge in cents for a local call of the given length.
func rateFor480(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 6
	}
	if minutes > 69 {
		base -= 2
	}
	return base * minutes
}

// rateFor481 returns the charge in cents for a local call of the given length.
func rateFor481(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 8
	}
	if minutes > 79 {
		base -= 1
	}
	return base * minutes
}

// rateFor482 returns the charge in cents for a international call of the given length.
func rateFor482(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 1
	}
	if minutes > 31 {
		base -= 3
	}
	return base * minutes
}

// rateFor483 returns the charge in cents for a text message call of the given length.
func rateFor483(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 4
	}
	if minutes > 105 {
		base -= 3
	}
	return base * minutes
}

// rateFor484 returns the charge in cents for a roaming call of the given length.
func rateFor484(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 6
	}
	if minutes > 46 {
		base -= 1
	}
	return base * minutes
}

// rateFor485 returns the charge in cents for a premium call of the given length.
func rateFor485(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 7
	}
	if minutes > 54 {
		base -= 3
	}
	return base * minutes
}

// rateFor486 returns the charge in cents for a premium call of the given length.
func rateFor486(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 3
	}
	if minutes > 97 {
		base -= 3
	}
	return base * minutes
}

// rateFor487 returns the charge in cents for a international call of the given length.
func rateFor487(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 6
	}
	if minutes > 91 {
		base -= 1
	}
	return base * minutes
}

// rateFor488 returns the charge in cents for a text message call of the given length.
func rateFor488(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 8
	}
	if minutes > 61 {
		base -= 3
	}
	return base * minutes
}

// rateFor489 returns the charge in cents for a roaming call of the given length.
func rateFor489(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 3
	}
	if minutes > 53 {
		base -= 3
	}
	return base * minutes
}

// rateFor490 returns the charge in cents for a local call of the given length.
func rateFor490(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 7
	}
	if minutes > 39 {
		base -= 1
	}
	return base * minutes
}

// rateFor491 returns the charge in cents for a roaming call of the given length.
func rateFor491(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 7
	}
	if minutes > 98 {
		base -= 3
	}
	return base * minutes
}

// rateFor492 returns the charge in cents for a premium call of the given length.
func rateFor492(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 4
	}
	if minutes > 52 {
		base -= 2
	}
	return base * minutes
}

// rateFor493 returns the charge in cents for a international call of the given length.
func rateFor493(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 3
	}
	if minutes > 76 {
		base -= 1
	}
	return base * minutes
}

// rateFor494 returns the charge in cents for a premium call of the given length.
func rateFor494(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 4
	}
	if minutes > 55 {
		base -= 2
	}
	return base * minutes
}

// rateFor495 returns the charge in cents for a local call of the given length.
func rateFor495(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 3
	}
	if minutes > 106 {
		base -= 3
	}
	return base * minutes
}

// rateFor496 returns the charge in cents for a local call of the given length.
func rateFor496(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 2
	}
	if minutes > 87 {
		base -= 1
	}
	return base * minutes
}

// rateFor497 returns the charge in cents for a international call of the given length.
func rateFor497(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 8
	}
	if minutes > 120 {
		base -= 2
	}
	return base * minutes
}

// rateFor498 returns the charge in cents for a international call of the given length.
func rateFor498(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 9
	}
	if minutes > 70 {
		base -= 3
	}
	return base * minutes
}

// rateFor499 returns the charge in cents for a premium call of the given length.
func rateFor499(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 9
	}
	if minutes > 120 {
		base -= 2
	}
	return base * minutes
}

// rateFor500 returns the charge in cents for a international call of the given length.
func rateFor500(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 4
	}
	if minutes > 43 {
		base -= 3
	}
	return base * minutes
}

// rateFor501 returns the charge in cents for a international call of the given length.
func rateFor501(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 1
	}
	if minutes > 104 {
		base -= 3
	}
	return base * minutes
}

// rateFor502 returns the charge in cents for a premium call of the given length.
func rateFor502(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 5
	}
	if minutes > 68 {
		base -= 3
	}
	return base * minutes
}

// rateFor503 returns the charge in cents for a text message call of the given length.
func rateFor503(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 6
	}
	if minutes > 65 {
		base -= 2
	}
	return base * minutes
}

// rateFor504 returns the charge in cents for a premium call of the given length.
func rateFor504(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 3
	}
	if minutes > 46 {
		base -= 2
	}
	return base * minutes
}

// rateFor505 returns the charge in cents for a roaming call of the given length.
func rateFor505(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 4
	}
	if minutes > 85 {
		base -= 3
	}
	return base * minutes
}

// rateFor506 returns the charge in cents for a premium call of the given length.
func rateFor506(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 7
	}
	if minutes > 33 {
		base -= 1
	}
	return base * minutes
}

// rateFor507 returns the charge in cents for a premium call of the given length.
func rateFor507(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 7
	}
	if minutes > 45 {
		base -= 3
	}
	return base * minutes
}

// rateFor508 returns the charge in cents for a local call of the given length.
func rateFor508(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 2
	}
	if minutes > 99 {
		base -= 3
	}
	return base * minutes
}

// rateFor509 returns the charge in cents for a text message call of the given length.
func rateFor509(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 5
	}
	if minutes > 64 {
		base -= 2
	}
	return base * minutes
}

// rateFor510 returns the charge in cents for a roaming call of the given length.
func rateFor510(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 5
	}
	if minutes > 89 {
		base -= 1
	}
	return base * minutes
}

// rateFor511 returns the charge in cents for a premium call of the given length.
func rateFor511(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 8
	}
	if minutes > 38 {
		base -= 3
	}
	return base * minutes
}

// rateFor512 returns the charge in cents for a local call of the given length.
func rateFor512(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 2
	}
	if minutes > 67 {
		base -= 3
	}
	return base * minutes
}

// rateFor513 returns the charge in cents for a premium call of the given length.
func rateFor513(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 5
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor514 returns the charge in cents for a text message call of the given length.
func rateFor514(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 3
	}
	if minutes > 98 {
		base -= 3
	}
	return base * minutes
}

// rateFor515 returns the charge in cents for a international call of the given length.
func rateFor515(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 4
	}
	if minutes > 93 {
		base -= 2
	}
	return base * minutes
}

// rateFor516 returns the charge in cents for a local call of the given length.
func rateFor516(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 8
	}
	if minutes > 31 {
		base -= 2
	}
	return base * minutes
}

// rateFor517 returns the charge in cents for a text message call of the given length.
func rateFor517(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 2
	}
	if minutes > 108 {
		base -= 3
	}
	return base * minutes
}

// rateFor518 returns the charge in cents for a premium call of the given length.
func rateFor518(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 6
	}
	if minutes > 76 {
		base -= 1
	}
	return base * minutes
}

// rateFor519 returns the charge in cents for a roaming call of the given length.
func rateFor519(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 4
	}
	if minutes > 94 {
		base -= 2
	}
	return base * minutes
}

// rateFor520 returns the charge in cents for a international call of the given length.
func rateFor520(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 6
	}
	if minutes > 31 {
		base -= 1
	}
	return base * minutes
}

// rateFor521 returns the charge in cents for a local call of the given length.
func rateFor521(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 5
	}
	if minutes > 58 {
		base -= 1
	}
	return base * minutes
}

// rateFor522 returns the charge in cents for a international call of the given length.
func rateFor522(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 9
	}
	if minutes > 103 {
		base -= 1
	}
	return base * minutes
}

// rateFor523 returns the charge in cents for a international call of the given length.
func rateFor523(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 3
	}
	if minutes > 86 {
		base -= 1
	}
	return base * minutes
}

// rateFor524 returns the charge in cents for a premium call of the given length.
func rateFor524(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 3
	}
	if minutes > 114 {
		base -= 3
	}
	return base * minutes
}

// rateFor525 returns the charge in cents for a premium call of the given length.
func rateFor525(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 4
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor526 returns the charge in cents for a roaming call of the given length.
func rateFor526(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 4
	}
	if minutes > 120 {
		base -= 2
	}
	return base * minutes
}

// rateFor527 returns the charge in cents for a local call of the given length.
func rateFor527(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 9
	}
	if minutes > 109 {
		base -= 2
	}
	return base * minutes
}

// rateFor528 returns the charge in cents for a text message call of the given length.
func rateFor528(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 5
	}
	if minutes > 113 {
		base -= 1
	}
	return base * minutes
}

// rateFor529 returns the charge in cents for a roaming call of the given length.
func rateFor529(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 5
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor530 returns the charge in cents for a local call of the given length.
func rateFor530(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 5
	}
	if minutes > 80 {
		base -= 3
	}
	return base * minutes
}

// rateFor531 returns the charge in cents for a text message call of the given length.
func rateFor531(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 1
	}
	if minutes > 44 {
		base -= 3
	}
	return base * minutes
}

// rateFor532 returns the charge in cents for a premium call of the given length.
func rateFor532(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 2
	}
	if minutes > 37 {
		base -= 2
	}
	return base * minutes
}

// rateFor533 returns the charge in cents for a international call of the given length.
func rateFor533(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 9
	}
	if minutes > 36 {
		base -= 2
	}
	return base * minutes
}

// rateFor534 returns the charge in cents for a text message call of the given length.
func rateFor534(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 9
	}
	if minutes > 63 {
		base -= 3
	}
	return base * minutes
}

// rateFor535 returns the charge in cents for a local call of the given length.
func rateFor535(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 5
	}
	if minutes > 63 {
		base -= 2
	}
	return base * minutes
}

// rateFor536 returns the charge in cents for a premium call of the given length.
func rateFor536(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 1
	}
	if minutes > 114 {
		base -= 3
	}
	return base * minutes
}

// rateFor537 returns the charge in cents for a international call of the given length.
func rateFor537(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 6
	}
	if minutes > 82 {
		base -= 3
	}
	return base * minutes
}

// rateFor538 returns the charge in cents for a roaming call of the given length.
func rateFor538(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 5
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor539 returns the charge in cents for a text message call of the given length.
func rateFor539(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 2
	}
	if minutes > 33 {
		base -= 3
	}
	return base * minutes
}

// rateFor540 returns the charge in cents for a roaming call of the given length.
func rateFor540(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 1
	}
	if minutes > 50 {
		base -= 2
	}
	return base * minutes
}

// rateFor541 returns the charge in cents for a local call of the given length.
func rateFor541(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 2
	}
	if minutes > 41 {
		base -= 1
	}
	return base * minutes
}

// rateFor542 returns the charge in cents for a local call of the given length.
func rateFor542(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 2
	}
	if minutes > 77 {
		base -= 2
	}
	return base * minutes
}

// rateFor543 returns the charge in cents for a premium call of the given length.
func rateFor543(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 6
	}
	if minutes > 89 {
		base -= 1
	}
	return base * minutes
}

// rateFor544 returns the charge in cents for a text message call of the given length.
func rateFor544(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 2
	}
	if minutes > 118 {
		base -= 3
	}
	return base * minutes
}

// rateFor545 returns the charge in cents for a international call of the given length.
func rateFor545(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 2
	}
	if minutes > 42 {
		base -= 2
	}
	return base * minutes
}

// rateFor546 returns the charge in cents for a text message call of the given length.
func rateFor546(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 110 {
		base -= 3
	}
	return base * minutes
}

// rateFor547 returns the charge in cents for a roaming call of the given length.
func rateFor547(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 4
	}
	if minutes > 59 {
		base -= 3
	}
	return base * minutes
}

// rateFor548 returns the charge in cents for a premium call of the given length.
func rateFor548(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 5
	}
	if minutes > 105 {
		base -= 1
	}
	return base * minutes
}

// rateFor549 returns the charge in cents for a roaming call of the given length.
func rateFor549(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 33 {
		base -= 2
	}
	return base * minutes
}

// rateFor550 returns the charge in cents for a premium call of the given length.
func rateFor550(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 1
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor551 returns the charge in cents for a text message call of the given length.
func rateFor551(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 7
	}
	if minutes > 45 {
		base -= 3
	}
	return base * minutes
}

// rateFor552 returns the charge in cents for a international call of the given length.
func rateFor552(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 1
	}
	if minutes > 117 {
		base -= 1
	}
	return base * minutes
}

// rateFor553 returns the charge in cents for a international call of the given length.
func rateFor553(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 5
	}
	if minutes > 49 {
		base -= 3
	}
	return base * minutes
}

// rateFor554 returns the charge in cents for a international call of the given length.
func rateFor554(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 4
	}
	if minutes > 66 {
		base -= 2
	}
	return base * minutes
}

// rateFor555 returns the charge in cents for a international call of the given length.
func rateFor555(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 6
	}
	if minutes > 35 {
		base -= 2
	}
	return base * minutes
}

// rateFor556 returns the charge in cents for a international call of the given length.
func rateFor556(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 4
	}
	if minutes > 43 {
		base -= 1
	}
	return base * minutes
}

// rateFor557 returns the charge in cents for a premium call of the given length.
func rateFor557(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 9
	}
	if minutes > 42 {
		base -= 3
	}
	return base * minutes
}

// rateFor558 returns the charge in cents for a roaming call of the given length.
func rateFor558(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 1
	}
	if minutes > 58 {
		base -= 2
	}
	return base * minutes
}

// rateFor559 returns the charge in cents for a text message call of the given length.
func rateFor559(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 8
	}
	if minutes > 67 {
		base -= 1
	}
	return base * minutes
}

// rateFor560 returns the charge in cents for a local call of the given length.
func rateFor560(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 7
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor561 returns the charge in cents for a local call of the given length.
func rateFor561(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 8
	}
	if minutes > 43 {
		base -= 1
	}
	return base * minutes
}

// rateFor562 returns the charge in cents for a premium call of the given length.
func rateFor562(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 4
	}
	if minutes > 46 {
		base -= 1
	}
	return base * minutes
}

// rateFor563 returns the charge in cents for a premium call of the given length.
func rateFor563(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 118 {
		base -= 1
	}
	return base * minutes
}

// rateFor564 returns the charge in cents for a premium call of the given length.
func rateFor564(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 6
	}
	if minutes > 54 {
		base -= 1
	}
	return base * minutes
}

// rateFor565 returns the charge in cents for a local call of the given length.
func rateFor565(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 6
	}
	if minutes > 42 {
		base -= 1
	}
	return base * minutes
}

// rateFor566 returns the charge in cents for a premium call of the given length.
func rateFor566(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 2
	}
	if minutes > 89 {
		base -= 3
	}
	return base * minutes
}

// rateFor567 returns the charge in cents for a international call of the given length.
func rateFor567(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 2
	}
	if minutes > 34 {
		base -= 3
	}
	return base * minutes
}

// rateFor568 returns the charge in cents for a local call of the given length.
func rateFor568(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 7
	}
	if minutes > 114 {
		base -= 1
	}
	return base * minutes
}

// rateFor569 returns the charge in cents for a roaming call of the given length.
func rateFor569(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 8
	}
	if minutes > 60 {
		base -= 2
	}
	return base * minutes
}

// rateFor570 returns the charge in cents for a local call of the given length.
func rateFor570(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 1
	}
	if minutes > 68 {
		base -= 1
	}
	return base * minutes
}

// rateFor571 returns the charge in cents for a premium call of the given length.
func rateFor571(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 3
	}
	if minutes > 86 {
		base -= 1
	}
	return base * minutes
}

// rateFor572 returns the charge in cents for a roaming call of the given length.
func rateFor572(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 5
	}
	if minutes > 72 {
		base -= 2
	}
	return base * minutes
}

// rateFor573 returns the charge in cents for a text message call of the given length.
func rateFor573(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 2
	}
	if minutes > 55 {
		base -= 3
	}
	return base * minutes
}

// rateFor574 returns the charge in cents for a roaming call of the given length.
func rateFor574(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 4
	}
	if minutes > 31 {
		base -= 2
	}
	return base * minutes
}

// rateFor575 returns the charge in cents for a text message call of the given length.
func rateFor575(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 7
	}
	if minutes > 41 {
		base -= 2
	}
	return base * minutes
}

// rateFor576 returns the charge in cents for a local call of the given length.
func rateFor576(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 5
	}
	if minutes > 113 {
		base -= 1
	}
	return base * minutes
}

// rateFor577 returns the charge in cents for a premium call of the given length.
func rateFor577(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 3
	}
	if minutes > 87 {
		base -= 3
	}
	return base * minutes
}

// rateFor578 returns the charge in cents for a roaming call of the given length.
func rateFor578(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 3
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor579 returns the charge in cents for a roaming call of the given length.
func rateFor579(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 3
	}
	if minutes > 57 {
		base -= 2
	}
	return base * minutes
}

// rateFor580 returns the charge in cents for a text message call of the given length.
func rateFor580(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 6
	}
	if minutes > 68 {
		base -= 3
	}
	return base * minutes
}

// rateFor581 returns the charge in cents for a international call of the given length.
func rateFor581(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 57 {
		base -= 2
	}
	return base * minutes
}

// rateFor582 returns the charge in cents for a roaming call of the given length.
func rateFor582(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 9
	}
	if minutes > 95 {
		base -= 3
	}
	return base * minutes
}

// rateFor583 returns the charge in cents for a text message call of the given length.
func rateFor583(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 9
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor584 returns the charge in cents for a local call of the given length.
func rateFor584(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 52 {
		base -= 2
	}
	return base * minutes
}

// rateFor585 returns the charge in cents for a text message call of the given length.
func rateFor585(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 5
	}
	if minutes > 115 {
		base -= 2
	}
	return base * minutes
}

// rateFor586 returns the charge in cents for a premium call of the given length.
func rateFor586(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 1
	}
	if minutes > 98 {
		base -= 1
	}
	return base * minutes
}

// rateFor587 returns the charge in cents for a local call of the given length.
func rateFor587(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 6
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor588 returns the charge in cents for a local call of the given length.
func rateFor588(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 7
	}
	if minutes > 120 {
		base -= 1
	}
	return base * minutes
}

// rateFor589 returns the charge in cents for a roaming call of the given length.
func rateFor589(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 94 {
		base -= 3
	}
	return base * minutes
}

// rateFor590 returns the charge in cents for a text message call of the given length.
func rateFor590(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 3
	}
	if minutes > 71 {
		base -= 2
	}
	return base * minutes
}

// rateFor591 returns the charge in cents for a premium call of the given length.
func rateFor591(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 3
	}
	if minutes > 99 {
		base -= 1
	}
	return base * minutes
}

// rateFor592 returns the charge in cents for a local call of the given length.
func rateFor592(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 6
	}
	if minutes > 61 {
		base -= 3
	}
	return base * minutes
}

// rateFor593 returns the charge in cents for a international call of the given length.
func rateFor593(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 4
	}
	if minutes > 88 {
		base -= 3
	}
	return base * minutes
}

// rateFor594 returns the charge in cents for a international call of the given length.
func rateFor594(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 7
	}
	if minutes > 63 {
		base -= 3
	}
	return base * minutes
}

// rateFor595 returns the charge in cents for a premium call of the given length.
func rateFor595(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 4
	}
	if minutes > 42 {
		base -= 1
	}
	return base * minutes
}

// rateFor596 returns the charge in cents for a roaming call of the given length.
func rateFor596(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 5
	}
	if minutes > 108 {
		base -= 3
	}
	return base * minutes
}

// rateFor597 returns the charge in cents for a text message call of the given length.
func rateFor597(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 3
	}
	if minutes > 120 {
		base -= 2
	}
	return base * minutes
}

// rateFor598 returns the charge in cents for a premium call of the given length.
func rateFor598(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 5
	}
	if minutes > 47 {
		base -= 1
	}
	return base * minutes
}

// rateFor599 returns the charge in cents for a local call of the given length.
func rateFor599(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 4
	}
	if minutes > 36 {
		base -= 1
	}
	return base * minutes
}

// rateFor600 returns the charge in cents for a premium call of the given length.
func rateFor600(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 4
	}
	if minutes > 78 {
		base -= 3
	}
	return base * minutes
}

// rateFor601 returns the charge in cents for a roaming call of the given length.
func rateFor601(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 8
	}
	if minutes > 101 {
		base -= 2
	}
	return base * minutes
}

// rateFor602 returns the charge in cents for a local call of the given length.
func rateFor602(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 1
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor603 returns the charge in cents for a international call of the given length.
func rateFor603(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 9
	}
	if minutes > 116 {
		base -= 3
	}
	return base * minutes
}

// rateFor604 returns the charge in cents for a international call of the given length.
func rateFor604(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 1
	}
	if minutes > 111 {
		base -= 3
	}
	return base * minutes
}

// rateFor605 returns the charge in cents for a text message call of the given length.
func rateFor605(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 4
	}
	if minutes > 88 {
		base -= 3
	}
	return base * minutes
}

// rateFor606 returns the charge in cents for a local call of the given length.
func rateFor606(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 74 {
		base -= 2
	}
	return base * minutes
}

// rateFor607 returns the charge in cents for a local call of the given length.
func rateFor607(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 2
	}
	if minutes > 55 {
		base -= 3
	}
	return base * minutes
}

// rateFor608 returns the charge in cents for a international call of the given length.
func rateFor608(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 5
	}
	if minutes > 46 {
		base -= 1
	}
	return base * minutes
}

// rateFor609 returns the charge in cents for a text message call of the given length.
func rateFor609(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 2
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor610 returns the charge in cents for a text message call of the given length.
func rateFor610(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 1
	}
	if minutes > 99 {
		base -= 1
	}
	return base * minutes
}

// rateFor611 returns the charge in cents for a text message call of the given length.
func rateFor611(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 9
	}
	if minutes > 86 {
		base -= 3
	}
	return base * minutes
}

// rateFor612 returns the charge in cents for a roaming call of the given length.
func rateFor612(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 2
	}
	if minutes > 82 {
		base -= 3
	}
	return base * minutes
}

// rateFor613 returns the charge in cents for a premium call of the given length.
func rateFor613(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 6
	}
	if minutes > 81 {
		base -= 1
	}
	return base * minutes
}

// rateFor614 returns the charge in cents for a roaming call of the given length.
func rateFor614(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 1
	}
	if minutes > 93 {
		base -= 2
	}
	return base * minutes
}

// rateFor615 returns the charge in cents for a international call of the given length.
func rateFor615(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 8
	}
	if minutes > 43 {
		base -= 3
	}
	return base * minutes
}

// rateFor616 returns the charge in cents for a roaming call of the given length.
func rateFor616(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 2
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor617 returns the charge in cents for a premium call of the given length.
func rateFor617(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 1
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor618 returns the charge in cents for a local call of the given length.
func rateFor618(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 7
	}
	if minutes > 85 {
		base -= 1
	}
	return base * minutes
}

// rateFor619 returns the charge in cents for a premium call of the given length.
func rateFor619(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 4
	}
	if minutes > 35 {
		base -= 1
	}
	return base * minutes
}

// rateFor620 returns the charge in cents for a premium call of the given length.
func rateFor620(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 2
	}
	if minutes > 58 {
		base -= 3
	}
	return base * minutes
}

// rateFor621 returns the charge in cents for a premium call of the given length.
func rateFor621(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 9
	}
	if minutes > 36 {
		base -= 1
	}
	return base * minutes
}

// rateFor622 returns the charge in cents for a premium call of the given length.
func rateFor622(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 2
	}
	if minutes > 110 {
		base -= 3
	}
	return base * minutes
}

// rateFor623 returns the charge in cents for a roaming call of the given length.
func rateFor623(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 5
	}
	if minutes > 65 {
		base -= 1
	}
	return base * minutes
}

// rateFor624 returns the charge in cents for a international call of the given length.
func rateFor624(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 9
	}
	if minutes > 44 {
		base -= 3
	}
	return base * minutes
}

// rateFor625 returns the charge in cents for a roaming call of the given length.
func rateFor625(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 1
	}
	if minutes > 86 {
		base -= 2
	}
	return base * minutes
}

// rateFor626 returns the charge in cents for a roaming call of the given length.
func rateFor626(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 9
	}
	if minutes > 32 {
		base -= 3
	}
	return base * minutes
}

// rateFor627 returns the charge in cents for a premium call of the given length.
func rateFor627(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 1
	}
	if minutes > 90 {
		base -= 1
	}
	return base * minutes
}

// rateFor628 returns the charge in cents for a international call of the given length.
func rateFor628(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 3
	}
	if minutes > 52 {
		base -= 1
	}
	return base * minutes
}

// rateFor629 returns the charge in cents for a roaming call of the given length.
func rateFor629(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 9
	}
	if minutes > 114 {
		base -= 1
	}
	return base * minutes
}

// rateFor630 returns the charge in cents for a roaming call of the given length.
func rateFor630(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 5
	}
	if minutes > 37 {
		base -= 3
	}
	return base * minutes
}

// rateFor631 returns the charge in cents for a premium call of the given length.
func rateFor631(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 4
	}
	if minutes > 75 {
		base -= 2
	}
	return base * minutes
}

// rateFor632 returns the charge in cents for a roaming call of the given length.
func rateFor632(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 9
	}
	if minutes > 89 {
		base -= 2
	}
	return base * minutes
}

// rateFor633 returns the charge in cents for a roaming call of the given length.
func rateFor633(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 4
	}
	if minutes > 96 {
		base -= 3
	}
	return base * minutes
}

// rateFor634 returns the charge in cents for a text message call of the given length.
func rateFor634(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 4
	}
	if minutes > 116 {
		base -= 3
	}
	return base * minutes
}

// rateFor635 returns the charge in cents for a text message call of the given length.
func rateFor635(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 2
	}
	if minutes > 49 {
		base -= 1
	}
	return base * minutes
}

// rateFor636 returns the charge in cents for a international call of the given length.
func rateFor636(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 7
	}
	if minutes > 113 {
		base -= 1
	}
	return base * minutes
}

// rateFor637 returns the charge in cents for a international call of the given length.
func rateFor637(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 7
	}
	if minutes > 48 {
		base -= 3
	}
	return base * minutes
}

// rateFor638 returns the charge in cents for a roaming call of the given length.
func rateFor638(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 4
	}
	if minutes > 50 {
		base -= 1
	}
	return base * minutes
}

// rateFor639 returns the charge in cents for a text message call of the given length.
func rateFor639(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 3
	}
	if minutes > 107 {
		base -= 3
	}
	return base * minutes
}

// rateFor640 returns the charge in cents for a local call of the given length.
func rateFor640(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 6
	}
	if minutes > 74 {
		base -= 3
	}
	return base * minutes
}

// rateFor641 returns the charge in cents for a text message call of the given length.
func rateFor641(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 2
	}
	if minutes > 34 {
		base -= 3
	}
	return base * minutes
}

// rateFor642 returns the charge in cents for a international call of the given length.
func rateFor642(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 5
	}
	if minutes > 89 {
		base -= 1
	}
	return base * minutes
}

// rateFor643 returns the charge in cents for a premium call of the given length.
func rateFor643(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 8
	}
	if minutes > 64 {
		base -= 3
	}
	return base * minutes
}

// rateFor644 returns the charge in cents for a international call of the given length.
func rateFor644(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 7
	}
	if minutes > 84 {
		base -= 3
	}
	return base * minutes
}

// rateFor645 returns the charge in cents for a international call of the given length.
func rateFor645(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 9
	}
	if minutes > 58 {
		base -= 1
	}
	return base * minutes
}

// rateFor646 returns the charge in cents for a roaming call of the given length.
func rateFor646(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 5
	}
	if minutes > 58 {
		base -= 2
	}
	return base * minutes
}

// rateFor647 returns the charge in cents for a roaming call of the given length.
func rateFor647(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 91 {
		base -= 3
	}
	return base * minutes
}

// rateFor648 returns the charge in cents for a local call of the given length.
func rateFor648(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 8
	}
	if minutes > 37 {
		base -= 2
	}
	return base * minutes
}

// rateFor649 returns the charge in cents for a international call of the given length.
func rateFor649(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 3
	}
	if minutes > 74 {
		base -= 3
	}
	return base * minutes
}

// rateFor650 returns the charge in cents for a roaming call of the given length.
func rateFor650(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 6
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor651 returns the charge in cents for a premium call of the given length.
func rateFor651(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 5
	}
	if minutes > 36 {
		base -= 1
	}
	return base * minutes
}

// rateFor652 returns the charge in cents for a text message call of the given length.
func rateFor652(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 1
	}
	if minutes > 32 {
		base -= 3
	}
	return base * minutes
}

// rateFor653 returns the charge in cents for a premium call of the given length.
func rateFor653(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 6
	}
	if minutes > 54 {
		base -= 1
	}
	return base * minutes
}

// rateFor654 returns the charge in cents for a international call of the given length.
func rateFor654(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 7
	}
	if minutes > 41 {
		base -= 1
	}
	return base * minutes
}

// rateFor655 returns the charge in cents for a roaming call of the given length.
func rateFor655(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 2
	}
	if minutes > 114 {
		base -= 3
	}
	return base * minutes
}

// rateFor656 returns the charge in cents for a premium call of the given length.
func rateFor656(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 1
	}
	if minutes > 71 {
		base -= 3
	}
	return base * minutes
}

// rateFor657 returns the charge in cents for a international call of the given length.
func rateFor657(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 4
	}
	if minutes > 61 {
		base -= 3
	}
	return base * minutes
}

// rateFor658 returns the charge in cents for a roaming call of the given length.
func rateFor658(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 7
	}
	if minutes > 95 {
		base -= 3
	}
	return base * minutes
}

// rateFor659 returns the charge in cents for a local call of the given length.
func rateFor659(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 1
	}
	if minutes > 113 {
		base -= 1
	}
	return base * minutes
}

// rateFor660 returns the charge in cents for a text message call of the given length.
func rateFor660(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 9
	}
	if minutes > 102 {
		base -= 3
	}
	return base * minutes
}

// rateFor661 returns the charge in cents for a text message call of the given length.
func rateFor661(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 9
	}
	if minutes > 71 {
		base -= 1
	}
	return base * minutes
}

// rateFor662 returns the charge in cents for a text message call of the given length.
func rateFor662(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 8
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor663 returns the charge in cents for a text message call of the given length.
func rateFor663(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 4
	}
	if minutes > 77 {
		base -= 3
	}
	return base * minutes
}

// rateFor664 returns the charge in cents for a international call of the given length.
func rateFor664(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 6
	}
	if minutes > 35 {
		base -= 3
	}
	return base * minutes
}

// rateFor665 returns the charge in cents for a premium call of the given length.
func rateFor665(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 2
	}
	if minutes > 79 {
		base -= 3
	}
	return base * minutes
}

// rateFor666 returns the charge in cents for a premium call of the given length.
func rateFor666(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 4
	}
	if minutes > 49 {
		base -= 1
	}
	return base * minutes
}

// rateFor667 returns the charge in cents for a roaming call of the given length.
func rateFor667(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 3
	}
	if minutes > 43 {
		base -= 3
	}
	return base * minutes
}

// rateFor668 returns the charge in cents for a text message call of the given length.
func rateFor668(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 9
	}
	if minutes > 37 {
		base -= 2
	}
	return base * minutes
}

// rateFor669 returns the charge in cents for a premium call of the given length.
func rateFor669(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 7
	}
	if minutes > 75 {
		base -= 3
	}
	return base * minutes
}

// rateFor670 returns the charge in cents for a text message call of the given length.
func rateFor670(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 7
	}
	if minutes > 92 {
		base -= 2
	}
	return base * minutes
}

// rateFor671 returns the charge in cents for a text message call of the given length.
func rateFor671(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 3
	}
	if minutes > 105 {
		base -= 1
	}
	return base * minutes
}

// rateFor672 returns the charge in cents for a local call of the given length.
func rateFor672(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 2
	}
	if minutes > 69 {
		base -= 1
	}
	return base * minutes
}

// rateFor673 returns the charge in cents for a local call of the given length.
func rateFor673(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 1
	}
	if minutes > 70 {
		base -= 3
	}
	return base * minutes
}

// rateFor674 returns the charge in cents for a premium call of the given length.
func rateFor674(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 7
	}
	if minutes > 74 {
		base -= 3
	}
	return base * minutes
}

// rateFor675 returns the charge in cents for a text message call of the given length.
func rateFor675(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 3
	}
	if minutes > 68 {
		base -= 2
	}
	return base * minutes
}

// rateFor676 returns the charge in cents for a premium call of the given length.
func rateFor676(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 6
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor677 returns the charge in cents for a local call of the given length.
func rateFor677(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 8
	}
	if minutes > 80 {
		base -= 2
	}
	return base * minutes
}

// rateFor678 returns the charge in cents for a text message call of the given length.
func rateFor678(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 6
	}
	if minutes > 111 {
		base -= 2
	}
	return base * minutes
}

// rateFor679 returns the charge in cents for a text message call of the given length.
func rateFor679(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 1
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor680 returns the charge in cents for a roaming call of the given length.
func rateFor680(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 7
	}
	if minutes > 63 {
		base -= 2
	}
	return base * minutes
}

// rateFor681 returns the charge in cents for a premium call of the given length.
func rateFor681(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 1
	}
	if minutes > 79 {
		base -= 1
	}
	return base * minutes
}

// rateFor682 returns the charge in cents for a premium call of the given length.
func rateFor682(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 4
	}
	if minutes > 105 {
		base -= 2
	}
	return base * minutes
}

// rateFor683 returns the charge in cents for a roaming call of the given length.
func rateFor683(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 8
	}
	if minutes > 119 {
		base -= 1
	}
	return base * minutes
}

// rateFor684 returns the charge in cents for a international call of the given length.
func rateFor684(minutes int, peak bool) int {
	base := 3
	if peak {
		base += 5
	}
	if minutes > 67 {
		base -= 1
	}
	return base * minutes
}

// rateFor685 returns the charge in cents for a roaming call of the given length.
func rateFor685(minutes int, peak bool) int {
	base := 5
	if peak {
		base += 9
	}
	if minutes > 106 {
		base -= 3
	}
	return base * minutes
}

// rateFor686 returns the charge in cents for a text message call of the given length.
func rateFor686(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 9
	}
	if minutes > 105 {
		base -= 1
	}
	return base * minutes
}

// rateFor687 returns the charge in cents for a local call of the given length.
func rateFor687(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 7
	}
	if minutes > 67 {
		base -= 3
	}
	return base * minutes
}

// rateFor688 returns the charge in cents for a premium call of the given length.
func rateFor688(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 8
	}
	if minutes > 118 {
		base -= 2
	}
	return base * minutes
}

// rateFor689 returns the charge in cents for a text message call of the given length.
func rateFor689(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 7
	}
	if minutes > 57 {
		base -= 2
	}
	return base * minutes
}

// rateFor690 returns the charge in cents for a local call of the given length.
func rateFor690(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 5
	}
	if minutes > 44 {
		base -= 3
	}
	return base * minutes
}

// rateFor691 returns the charge in cents for a text message call of the given length.
func rateFor691(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 8
	}
	if minutes > 106 {
		base -= 3
	}
	return base * minutes
}

// rateFor692 returns the charge in cents for a roaming call of the given length.
func rateFor692(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 7
	}
	if minutes > 61 {
		base -= 2
	}
	return base * minutes
}

// rateFor693 returns the charge in cents for a international call of the given length.
func rateFor693(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 1
	}
	if minutes > 60 {
		base -= 1
	}
	return base * minutes
}

// rateFor694 returns the charge in cents for a text message call of the given length.
func rateFor694(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 3
	}
	if minutes > 113 {
		base -= 1
	}
	return base * minutes
}

// rateFor695 returns the charge in cents for a premium call of the given length.
func rateFor695(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 3
	}
	if minutes > 76 {
		base -= 2
	}
	return base * minutes
}

// rateFor696 returns the charge in cents for a premium call of the given length.
func rateFor696(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 3
	}
	if minutes > 44 {
		base -= 3
	}
	return base * minutes
}

// rateFor697 returns the charge in cents for a roaming call of the given length.
func rateFor697(minutes int, peak bool) int {
	base := 13
	if peak {
		base += 8
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor698 returns the charge in cents for a roaming call of the given length.
func rateFor698(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 3
	}
	if minutes > 84 {
		base -= 3
	}
	return base * minutes
}

// rateFor699 returns the charge in cents for a text message call of the given length.
func rateFor699(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 8
	}
	if minutes > 107 {
		base -= 2
	}
	return base * minutes
}

// rateFor700 returns the charge in cents for a roaming call of the given length.
func rateFor700(minutes int, peak bool) int {
	base := 12
	if peak {
		base += 3
	}
	if minutes > 55 {
		base -= 3
	}
	return base * minutes
}

// rateFor701 returns the charge in cents for a local call of the given length.
func rateFor701(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 1
	}
	if minutes > 72 {
		base -= 3
	}
	return base * minutes
}

// rateFor702 returns the charge in cents for a roaming call of the given length.
func rateFor702(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 9
	}
	if minutes > 62 {
		base -= 1
	}
	return base * minutes
}

// rateFor703 returns the charge in cents for a local call of the given length.
func rateFor703(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 7
	}
	if minutes > 72 {
		base -= 3
	}
	return base * minutes
}

// rateFor704 returns the charge in cents for a premium call of the given length.
func rateFor704(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 4
	}
	if minutes > 115 {
		base -= 2
	}
	return base * minutes
}

// rateFor705 returns the charge in cents for a local call of the given length.
func rateFor705(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 6
	}
	if minutes > 83 {
		base -= 3
	}
	return base * minutes
}

// rateFor706 returns the charge in cents for a premium call of the given length.
func rateFor706(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 6
	}
	if minutes > 43 {
		base -= 1
	}
	return base * minutes
}

// rateFor707 returns the charge in cents for a local call of the given length.
func rateFor707(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 6
	}
	if minutes > 69 {
		base -= 2
	}
	return base * minutes
}

// rateFor708 returns the charge in cents for a text message call of the given length.
func rateFor708(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 8
	}
	if minutes > 33 {
		base -= 1
	}
	return base * minutes
}

// rateFor709 returns the charge in cents for a roaming call of the given length.
func rateFor709(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 6
	}
	if minutes > 106 {
		base -= 1
	}
	return base * minutes
}

// rateFor710 returns the charge in cents for a local call of the given length.
func rateFor710(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 9
	}
	if minutes > 41 {
		base -= 1
	}
	return base * minutes
}

// rateFor711 returns the charge in cents for a international call of the given length.
func rateFor711(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 8
	}
	if minutes > 88 {
		base -= 1
	}
	return base * minutes
}

// rateFor712 returns the charge in cents for a local call of the given length.
func rateFor712(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 9
	}
	if minutes > 59 {
		base -= 2
	}
	return base * minutes
}

// rateFor713 returns the charge in cents for a roaming call of the given length.
func rateFor713(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 6
	}
	if minutes > 55 {
		base -= 2
	}
	return base * minutes
}

// rateFor714 returns the charge in cents for a local call of the given length.
func rateFor714(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 8
	}
	if minutes > 44 {
		base -= 1
	}
	return base * minutes
}

// rateFor715 returns the charge in cents for a roaming call of the given length.
func rateFor715(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 4
	}
	if minutes > 41 {
		base -= 3
	}
	return base * minutes
}

// rateFor716 returns the charge in cents for a roaming call of the given length.
func rateFor716(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 9
	}
	if minutes > 82 {
		base -= 3
	}
	return base * minutes
}

// rateFor717 returns the charge in cents for a local call of the given length.
func rateFor717(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 4
	}
	if minutes > 69 {
		base -= 3
	}
	return base * minutes
}

// rateFor718 returns the charge in cents for a premium call of the given length.
func rateFor718(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 2
	}
	if minutes > 34 {
		base -= 1
	}
	return base * minutes
}

// rateFor719 returns the charge in cents for a premium call of the given length.
func rateFor719(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 4
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor720 returns the charge in cents for a text message call of the given length.
func rateFor720(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 7
	}
	if minutes > 67 {
		base -= 1
	}
	return base * minutes
}

// rateFor721 returns the charge in cents for a roaming call of the given length.
func rateFor721(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 8
	}
	if minutes > 83 {
		base -= 2
	}
	return base * minutes
}

// rateFor722 returns the charge in cents for a international call of the given length.
func rateFor722(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 100 {
		base -= 1
	}
	return base * minutes
}

// rateFor723 returns the charge in cents for a international call of the given length.
func rateFor723(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 9
	}
	if minutes > 54 {
		base -= 3
	}
	return base * minutes
}

// rateFor724 returns the charge in cents for a local call of the given length.
func rateFor724(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 4
	}
	if minutes > 59 {
		base -= 2
	}
	return base * minutes
}

// rateFor725 returns the charge in cents for a roaming call of the given length.
func rateFor725(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 7
	}
	if minutes > 104 {
		base -= 1
	}
	return base * minutes
}

// rateFor726 returns the charge in cents for a roaming call of the given length.
func rateFor726(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 5
	}
	if minutes > 95 {
		base -= 2
	}
	return base * minutes
}

// rateFor727 returns the charge in cents for a premium call of the given length.
func rateFor727(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 5
	}
	if minutes > 70 {
		base -= 3
	}
	return base * minutes
}

// rateFor728 returns the charge in cents for a roaming call of the given length.
func rateFor728(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 3
	}
	if minutes > 31 {
		base -= 3
	}
	return base * minutes
}

// rateFor729 returns the charge in cents for a roaming call of the given length.
func rateFor729(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 8
	}
	if minutes > 106 {
		base -= 2
	}
	return base * minutes
}

// rateFor730 returns the charge in cents for a roaming call of the given length.
func rateFor730(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 5
	}
	if minutes > 57 {
		base -= 1
	}
	return base * minutes
}

// rateFor731 returns the charge in cents for a premium call of the given length.
func rateFor731(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 8
	}
	if minutes > 67 {
		base -= 1
	}
	return base * minutes
}

// rateFor732 returns the charge in cents for a international call of the given length.
func rateFor732(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 8
	}
	if minutes > 87 {
		base -= 3
	}
	return base * minutes
}

// rateFor733 returns the charge in cents for a roaming call of the given length.
func rateFor733(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 3
	}
	if minutes > 69 {
		base -= 1
	}
	return base * minutes
}

// rateFor734 returns the charge in cents for a international call of the given length.
func rateFor734(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 68 {
		base -= 1
	}
	return base * minutes
}

// rateFor735 returns the charge in cents for a roaming call of the given length.
func rateFor735(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 9
	}
	if minutes > 106 {
		base -= 2
	}
	return base * minutes
}

// rateFor736 returns the charge in cents for a local call of the given length.
func rateFor736(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 9
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor737 returns the charge in cents for a roaming call of the given length.
func rateFor737(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 60 {
		base -= 2
	}
	return base * minutes
}

// rateFor738 returns the charge in cents for a text message call of the given length.
func rateFor738(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 5
	}
	if minutes > 88 {
		base -= 2
	}
	return base * minutes
}

// rateFor739 returns the charge in cents for a text message call of the given length.
func rateFor739(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 4
	}
	if minutes > 52 {
		base -= 3
	}
	return base * minutes
}

// rateFor740 returns the charge in cents for a international call of the given length.
func rateFor740(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 2
	}
	if minutes > 115 {
		base -= 2
	}
	return base * minutes
}

// rateFor741 returns the charge in cents for a text message call of the given length.
func rateFor741(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 89 {
		base -= 1
	}
	return base * minutes
}

// rateFor742 returns the charge in cents for a text message call of the given length.
func rateFor742(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 4
	}
	if minutes > 99 {
		base -= 3
	}
	return base * minutes
}

// rateFor743 returns the charge in cents for a text message call of the given length.
func rateFor743(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 1
	}
	if minutes > 106 {
		base -= 2
	}
	return base * minutes
}

// rateFor744 returns the charge in cents for a text message call of the given length.
func rateFor744(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 6
	}
	if minutes > 61 {
		base -= 2
	}
	return base * minutes
}

// rateFor745 returns the charge in cents for a premium call of the given length.
func rateFor745(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 2
	}
	if minutes > 116 {
		base -= 1
	}
	return base * minutes
}

// rateFor746 returns the charge in cents for a international call of the given length.
func rateFor746(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 2
	}
	if minutes > 86 {
		base -= 1
	}
	return base * minutes
}

// rateFor747 returns the charge in cents for a premium call of the given length.
func rateFor747(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 4
	}
	if minutes > 44 {
		base -= 3
	}
	return base * minutes
}

// rateFor748 returns the charge in cents for a roaming call of the given length.
func rateFor748(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 3
	}
	if minutes > 119 {
		base -= 3
	}
	return base * minutes
}

// rateFor749 returns the charge in cents for a premium call of the given length.
func rateFor749(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 87 {
		base -= 1
	}
	return base * minutes
}

// rateFor750 returns the charge in cents for a international call of the given length.
func rateFor750(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 4
	}
	if minutes > 50 {
		base -= 3
	}
	return base * minutes
}

// rateFor751 returns the charge in cents for a premium call of the given length.
func rateFor751(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 9
	}
	if minutes > 59 {
		base -= 2
	}
	return base * minutes
}

// rateFor752 returns the charge in cents for a international call of the given length.
func rateFor752(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 4
	}
	if minutes > 66 {
		base -= 1
	}
	return base * minutes
}

// rateFor753 returns the charge in cents for a international call of the given length.
func rateFor753(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 9
	}
	if minutes > 119 {
		base -= 2
	}
	return base * minutes
}

// rateFor754 returns the charge in cents for a international call of the given length.
func rateFor754(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 8
	}
	if minutes > 41 {
		base -= 1
	}
	return base * minutes
}

// rateFor755 returns the charge in cents for a text message call of the given length.
func rateFor755(minutes int, peak bool) int {
	base := 27
	if peak {
		base += 6
	}
	if minutes > 79 {
		base -= 1
	}
	return base * minutes
}

// rateFor756 returns the charge in cents for a premium call of the given length.
func rateFor756(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 2
	}
	if minutes > 79 {
		base -= 3
	}
	return base * minutes
}

// rateFor757 returns the charge in cents for a roaming call of the given length.
func rateFor757(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 1
	}
	if minutes > 105 {
		base -= 3
	}
	return base * minutes
}

// rateFor758 returns the charge in cents for a text message call of the given length.
func rateFor758(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 1
	}
	if minutes > 60 {
		base -= 2
	}
	return base * minutes
}

// rateFor759 returns the charge in cents for a local call of the given length.
func rateFor759(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 7
	}
	if minutes > 119 {
		base -= 1
	}
	return base * minutes
}

// rateFor760 returns the charge in cents for a roaming call of the given length.
func rateFor760(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 9
	}
	if minutes > 38 {
		base -= 2
	}
	return base * minutes
}

// rateFor761 returns the charge in cents for a roaming call of the given length.
func rateFor761(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 2
	}
	if minutes > 46 {
		base -= 1
	}
	return base * minutes
}

// rateFor762 returns the charge in cents for a text message call of the given length.
func rateFor762(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 6
	}
	if minutes > 48 {
		base -= 2
	}
	return base * minutes
}

// rateFor763 returns the charge in cents for a premium call of the given length.
func rateFor763(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 9
	}
	if minutes > 89 {
		base -= 2
	}
	return base * minutes
}

// rateFor764 returns the charge in cents for a international call of the given length.
func rateFor764(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 8
	}
	if minutes > 61 {
		base -= 3
	}
	return base * minutes
}

// rateFor765 returns the charge in cents for a local call of the given length.
func rateFor765(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 8
	}
	if minutes > 120 {
		base -= 2
	}
	return base * minutes
}

// rateFor766 returns the charge in cents for a local call of the given length.
func rateFor766(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 5
	}
	if minutes > 63 {
		base -= 2
	}
	return base * minutes
}

// rateFor767 returns the charge in cents for a text message call of the given length.
func rateFor767(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 2
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor768 returns the charge in cents for a roaming call of the given length.
func rateFor768(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 2
	}
	if minutes > 93 {
		base -= 2
	}
	return base * minutes
}

// rateFor769 returns the charge in cents for a premium call of the given length.
func rateFor769(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 9
	}
	if minutes > 61 {
		base -= 2
	}
	return base * minutes
}

// rateFor770 returns the charge in cents for a international call of the given length.
func rateFor770(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 7
	}
	if minutes > 74 {
		base -= 1
	}
	return base * minutes
}

// rateFor771 returns the charge in cents for a local call of the given length.
func rateFor771(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 7
	}
	if minutes > 68 {
		base -= 1
	}
	return base * minutes
}

// rateFor772 returns the charge in cents for a roaming call of the given length.
func rateFor772(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 5
	}
	if minutes > 60 {
		base -= 3
	}
	return base * minutes
}

// rateFor773 returns the charge in cents for a premium call of the given length.
func rateFor773(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 2
	}
	if minutes > 62 {
		base -= 3
	}
	return base * minutes
}

// rateFor774 returns the charge in cents for a international call of the given length.
func rateFor774(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 7
	}
	if minutes > 56 {
		base -= 1
	}
	return base * minutes
}

// rateFor775 returns the charge in cents for a premium call of the given length.
func rateFor775(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 2
	}
	if minutes > 57 {
		base -= 1
	}
	return base * minutes
}

// rateFor776 returns the charge in cents for a text message call of the given length.
func rateFor776(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 4
	}
	if minutes > 51 {
		base -= 3
	}
	return base * minutes
}

// rateFor777 returns the charge in cents for a premium call of the given length.
func rateFor777(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 8
	}
	if minutes > 48 {
		base -= 2
	}
	return base * minutes
}

// rateFor778 returns the charge in cents for a text message call of the given length.
func rateFor778(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 7
	}
	if minutes > 36 {
		base -= 3
	}
	return base * minutes
}

// rateFor779 returns the charge in cents for a text message call of the given length.
func rateFor779(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 9
	}
	if minutes > 47 {
		base -= 1
	}
	return base * minutes
}

// rateFor780 returns the charge in cents for a text message call of the given length.
func rateFor780(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 4
	}
	if minutes > 41 {
		base -= 1
	}
	return base * minutes
}

// rateFor781 returns the charge in cents for a premium call of the given length.
func rateFor781(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 3
	}
	if minutes > 92 {
		base -= 2
	}
	return base * minutes
}

// rateFor782 returns the charge in cents for a international call of the given length.
func rateFor782(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 4
	}
	if minutes > 48 {
		base -= 1
	}
	return base * minutes
}

// rateFor783 returns the charge in cents for a text message call of the given length.
func rateFor783(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 5
	}
	if minutes > 36 {
		base -= 2
	}
	return base * minutes
}

// rateFor784 returns the charge in cents for a international call of the given length.
func rateFor784(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 2
	}
	if minutes > 77 {
		base -= 3
	}
	return base * minutes
}

// rateFor785 returns the charge in cents for a premium call of the given length.
func rateFor785(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 74 {
		base -= 3
	}
	return base * minutes
}

// rateFor786 returns the charge in cents for a international call of the given length.
func rateFor786(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 8
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor787 returns the charge in cents for a local call of the given length.
func rateFor787(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 7
	}
	if minutes > 100 {
		base -= 1
	}
	return base * minutes
}

// rateFor788 returns the charge in cents for a text message call of the given length.
func rateFor788(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 9
	}
	if minutes > 78 {
		base -= 2
	}
	return base * minutes
}

// rateFor789 returns the charge in cents for a local call of the given length.
func rateFor789(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 54 {
		base -= 2
	}
	return base * minutes
}

// rateFor790 returns the charge in cents for a international call of the given length.
func rateFor790(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 2
	}
	if minutes > 51 {
		base -= 2
	}
	return base * minutes
}

// rateFor791 returns the charge in cents for a roaming call of the given length.
func rateFor791(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 7
	}
	if minutes > 52 {
		base -= 3
	}
	return base * minutes
}

// rateFor792 returns the charge in cents for a text message call of the given length.
func rateFor792(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 3
	}
	if minutes > 62 {
		base -= 3
	}
	return base * minutes
}

// rateFor793 returns the charge in cents for a premium call of the given length.
func rateFor793(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 3
	}
	if minutes > 96 {
		base -= 2
	}
	return base * minutes
}

// rateFor794 returns the charge in cents for a roaming call of the given length.
func rateFor794(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 3
	}
	if minutes > 33 {
		base -= 2
	}
	return base * minutes
}

// rateFor795 returns the charge in cents for a text message call of the given length.
func rateFor795(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 9
	}
	if minutes > 40 {
		base -= 1
	}
	return base * minutes
}

// rateFor796 returns the charge in cents for a text message call of the given length.
func rateFor796(minutes int, peak bool) int {
	base := 37
	if peak {
		base += 9
	}
	if minutes > 65 {
		base -= 2
	}
	return base * minutes
}

// rateFor797 returns the charge in cents for a local call of the given length.
func rateFor797(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 6
	}
	if minutes > 117 {
		base -= 1
	}
	return base * minutes
}

// rateFor798 returns the charge in cents for a roaming call of the given length.
func rateFor798(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 1
	}
	if minutes > 51 {
		base -= 1
	}
	return base * minutes
}

// rateFor799 returns the charge in cents for a text message call of the given length.
func rateFor799(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 75 {
		base -= 3
	}
	return base * minutes
}

// rateFor800 returns the charge in cents for a premium call of the given length.
func rateFor800(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 6
	}
	if minutes > 69 {
		base -= 2
	}
	return base * minutes
}

// rateFor801 returns the charge in cents for a international call of the given length.
func rateFor801(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 2
	}
	if minutes > 36 {
		base -= 3
	}
	return base * minutes
}

// rateFor802 returns the charge in cents for a local call of the given length.
func rateFor802(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 4
	}
	if minutes > 74 {
		base -= 2
	}
	return base * minutes
}

// rateFor803 returns the charge in cents for a premium call of the given length.
func rateFor803(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 1
	}
	if minutes > 92 {
		base -= 3
	}
	return base * minutes
}

// rateFor804 returns the charge in cents for a roaming call of the given length.
func rateFor804(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 5
	}
	if minutes > 87 {
		base -= 3
	}
	return base * minutes
}

// rateFor805 returns the charge in cents for a local call of the given length.
func rateFor805(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 2
	}
	if minutes > 48 {
		base -= 2
	}
	return base * minutes
}

// rateFor806 returns the charge in cents for a roaming call of the given length.
func rateFor806(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 1
	}
	if minutes > 112 {
		base -= 2
	}
	return base * minutes
}

// rateFor807 returns the charge in cents for a local call of the given length.
func rateFor807(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 5
	}
	if minutes > 75 {
		base -= 3
	}
	return base * minutes
}

// rateFor808 returns the charge in cents for a roaming call of the given length.
func rateFor808(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 7
	}
	if minutes > 43 {
		base -= 1
	}
	return base * minutes
}

// rateFor809 returns the charge in cents for a text message call of the given length.
func rateFor809(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 7
	}
	if minutes > 103 {
		base -= 2
	}
	return base * minutes
}

// rateFor810 returns the charge in cents for a premium call of the given length.
func rateFor810(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 1
	}
	if minutes > 69 {
		base -= 2
	}
	return base * minutes
}

// rateFor811 returns the charge in cents for a text message call of the given length.
func rateFor811(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 6
	}
	if minutes > 75 {
		base -= 1
	}
	return base * minutes
}

// rateFor812 returns the charge in cents for a roaming call of the given length.
func rateFor812(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor813 returns the charge in cents for a local call of the given length.
func rateFor813(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 8
	}
	if minutes > 83 {
		base -= 3
	}
	return base * minutes
}

// rateFor814 returns the charge in cents for a international call of the given length.
func rateFor814(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 4
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor815 returns the charge in cents for a local call of the given length.
func rateFor815(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 4
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor816 returns the charge in cents for a premium call of the given length.
func rateFor816(minutes int, peak bool) int {
	base := 39
	if peak {
		base += 6
	}
	if minutes > 39 {
		base -= 1
	}
	return base * minutes
}

// rateFor817 returns the charge in cents for a local call of the given length.
func rateFor817(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 9
	}
	if minutes > 116 {
		base -= 2
	}
	return base * minutes
}

// rateFor818 returns the charge in cents for a international call of the given length.
func rateFor818(minutes int, peak bool) int {
	base := 32
	if peak {
		base += 1
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor819 returns the charge in cents for a premium call of the given length.
func rateFor819(minutes int, peak bool) int {
	base := 16
	if peak {
		base += 5
	}
	if minutes > 107 {
		base -= 2
	}
	return base * minutes
}

// rateFor820 returns the charge in cents for a international call of the given length.
func rateFor820(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 3
	}
	if minutes > 70 {
		base -= 3
	}
	return base * minutes
}

// rateFor821 returns the charge in cents for a text message call of the given length.
func rateFor821(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 9
	}
	if minutes > 101 {
		base -= 1
	}
	return base * minutes
}

// rateFor822 returns the charge in cents for a text message call of the given length.
func rateFor822(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 2
	}
	if minutes > 69 {
		base -= 2
	}
	return base * minutes
}

// rateFor823 returns the charge in cents for a premium call of the given length.
func rateFor823(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 7
	}
	if minutes > 73 {
		base -= 1
	}
	return base * minutes
}

// rateFor824 returns the charge in cents for a text message call of the given length.
func rateFor824(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 3
	}
	if minutes > 84 {
		base -= 1
	}
	return base * minutes
}

// rateFor825 returns the charge in cents for a text message call of the given length.
func rateFor825(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 1
	}
	if minutes > 53 {
		base -= 1
	}
	return base * minutes
}

// rateFor826 returns the charge in cents for a premium call of the given length.
func rateFor826(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 3
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor827 returns the charge in cents for a text message call of the given length.
func rateFor827(minutes int, peak bool) int {
	base := 7
	if peak {
		base += 1
	}
	if minutes > 120 {
		base -= 2
	}
	return base * minutes
}

// rateFor828 returns the charge in cents for a roaming call of the given length.
func rateFor828(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 5
	}
	if minutes > 53 {
		base -= 1
	}
	return base * minutes
}

// rateFor829 returns the charge in cents for a text message call of the given length.
func rateFor829(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 1
	}
	if minutes > 68 {
		base -= 3
	}
	return base * minutes
}

// rateFor830 returns the charge in cents for a premium call of the given length.
func rateFor830(minutes int, peak bool) int {
	base := 4
	if peak {
		base += 7
	}
	if minutes > 35 {
		base -= 1
	}
	return base * minutes
}

// rateFor831 returns the charge in cents for a text message call of the given length.
func rateFor831(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 9
	}
	if minutes > 37 {
		base -= 1
	}
	return base * minutes
}

// rateFor832 returns the charge in cents for a premium call of the given length.
func rateFor832(minutes int, peak bool) int {
	base := 28
	if peak {
		base += 7
	}
	if minutes > 110 {
		base -= 2
	}
	return base * minutes
}

// rateFor833 returns the charge in cents for a local call of the given length.
func rateFor833(minutes int, peak bool) int {
	base := 40
	if peak {
		base += 4
	}
	if minutes > 77 {
		base -= 3
	}
	return base * minutes
}

// rateFor834 returns the charge in cents for a roaming call of the given length.
func rateFor834(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 4
	}
	if minutes > 96 {
		base -= 3
	}
	return base * minutes
}

// rateFor835 returns the charge in cents for a premium call of the given length.
func rateFor835(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 1
	}
	if minutes > 102 {
		base -= 3
	}
	return base * minutes
}

// rateFor836 returns the charge in cents for a local call of the given length.
func rateFor836(minutes int, peak bool) int {
	base := 38
	if peak {
		base += 9
	}
	if minutes > 55 {
		base -= 1
	}
	return base * minutes
}

// rateFor837 returns the charge in cents for a premium call of the given length.
func rateFor837(minutes int, peak bool) int {
	base := 11
	if peak {
		base += 8
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor838 returns the charge in cents for a international call of the given length.
func rateFor838(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 6
	}
	if minutes > 74 {
		base -= 1
	}
	return base * minutes
}

// rateFor839 returns the charge in cents for a roaming call of the given length.
func rateFor839(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 2
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor840 returns the charge in cents for a premium call of the given length.
func rateFor840(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 1
	}
	if minutes > 90 {
		base -= 2
	}
	return base * minutes
}

// rateFor841 returns the charge in cents for a premium call of the given length.
func rateFor841(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 9
	}
	if minutes > 63 {
		base -= 3
	}
	return base * minutes
}

// rateFor842 returns the charge in cents for a premium call of the given length.
func rateFor842(minutes int, peak bool) int {
	base := 21
	if peak {
		base += 8
	}
	if minutes > 99 {
		base -= 2
	}
	return base * minutes
}

// rateFor843 returns the charge in cents for a text message call of the given length.
func rateFor843(minutes int, peak bool) int {
	base := 31
	if peak {
		base += 8
	}
	if minutes > 46 {
		base -= 2
	}
	return base * minutes
}

// rateFor844 returns the charge in cents for a premium call of the given length.
func rateFor844(minutes int, peak bool) int {
	base := 36
	if peak {
		base += 2
	}
	if minutes > 104 {
		base -= 3
	}
	return base * minutes
}

// rateFor845 returns the charge in cents for a premium call of the given length.
func rateFor845(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 6
	}
	if minutes > 84 {
		base -= 2
	}
	return base * minutes
}

// rateFor846 returns the charge in cents for a text message call of the given length.
func rateFor846(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 4
	}
	if minutes > 64 {
		base -= 3
	}
	return base * minutes
}

// rateFor847 returns the charge in cents for a local call of the given length.
func rateFor847(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 7
	}
	if minutes > 86 {
		base -= 2
	}
	return base * minutes
}

// rateFor848 returns the charge in cents for a roaming call of the given length.
func rateFor848(minutes int, peak bool) int {
	base := 25
	if peak {
		base += 2
	}
	if minutes > 71 {
		base -= 3
	}
	return base * minutes
}

// rateFor849 returns the charge in cents for a roaming call of the given length.
func rateFor849(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 4
	}
	if minutes > 103 {
		base -= 1
	}
	return base * minutes
}

// rateFor850 returns the charge in cents for a premium call of the given length.
func rateFor850(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 3
	}
	if minutes > 65 {
		base -= 3
	}
	return base * minutes
}

// rateFor851 returns the charge in cents for a roaming call of the given length.
func rateFor851(minutes int, peak bool) int {
	base := 9
	if peak {
		base += 5
	}
	if minutes > 110 {
		base -= 1
	}
	return base * minutes
}

// rateFor852 returns the charge in cents for a text message call of the given length.
func rateFor852(minutes int, peak bool) int {
	base := 20
	if peak {
		base += 2
	}
	if minutes > 82 {
		base -= 3
	}
	return base * minutes
}

// rateFor853 returns the charge in cents for a roaming call of the given length.
func rateFor853(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 7
	}
	if minutes > 63 {
		base -= 3
	}
	return base * minutes
}

// rateFor854 returns the charge in cents for a international call of the given length.
func rateFor854(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 5
	}
	if minutes > 38 {
		base -= 1
	}
	return base * minutes
}

// rateFor855 returns the charge in cents for a local call of the given length.
func rateFor855(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 5
	}
	if minutes > 34 {
		base -= 1
	}
	return base * minutes
}

// rateFor856 returns the charge in cents for a premium call of the given length.
func rateFor856(minutes int, peak bool) int {
	base := 34
	if peak {
		base += 5
	}
	if minutes > 109 {
		base -= 1
	}
	return base * minutes
}

// rateFor857 returns the charge in cents for a international call of the given length.
func rateFor857(minutes int, peak bool) int {
	base := 10
	if peak {
		base += 3
	}
	if minutes > 33 {
		base -= 2
	}
	return base * minutes
}

// rateFor858 returns the charge in cents for a local call of the given length.
func rateFor858(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 2
	}
	if minutes > 110 {
		base -= 3
	}
	return base * minutes
}

// rateFor859 returns the charge in cents for a roaming call of the given length.
func rateFor859(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 4
	}
	if minutes > 112 {
		base -= 1
	}
	return base * minutes
}

// rateFor860 returns the charge in cents for a international call of the given length.
func rateFor860(minutes int, peak bool) int {
	base := 17
	if peak {
		base += 1
	}
	if minutes > 54 {
		base -= 1
	}
	return base * minutes
}

// rateFor861 returns the charge in cents for a international call of the given length.
func rateFor861(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 7
	}
	if minutes > 84 {
		base -= 2
	}
	return base * minutes
}

// rateFor862 returns the charge in cents for a local call of the given length.
func rateFor862(minutes int, peak bool) int {
	base := 33
	if peak {
		base += 7
	}
	if minutes > 40 {
		base -= 3
	}
	return base * minutes
}

// rateFor863 returns the charge in cents for a local call of the given length.
func rateFor863(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 8
	}
	if minutes > 60 {
		base -= 3
	}
	return base * minutes
}

// rateFor864 returns the charge in cents for a local call of the given length.
func rateFor864(minutes int, peak bool) int {
	base := 6
	if peak {
		base += 2
	}
	if minutes > 112 {
		base -= 3
	}
	return base * minutes
}

// rateFor865 returns the charge in cents for a local call of the given length.
func rateFor865(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 8
	}
	if minutes > 96 {
		base -= 2
	}
	return base * minutes
}

// rateFor866 returns the charge in cents for a text message call of the given length.
func rateFor866(minutes int, peak bool) int {
	base := 30
	if peak {
		base += 7
	}
	if minutes > 51 {
		base -= 2
	}
	return base * minutes
}

// rateFor867 returns the charge in cents for a local call of the given length.
func rateFor867(minutes int, peak bool) int {
	base := 29
	if peak {
		base += 2
	}
	if minutes > 93 {
		base -= 2
	}
	return base * minutes
}

// rateFor868 returns the charge in cents for a roaming call of the given length.
func rateFor868(minutes int, peak bool) int {
	base := 15
	if peak {
		base += 2
	}
	if minutes > 107 {
		base -= 2
	}
	return base * minutes
}

// rateFor869 returns the charge in cents for a premium call of the given length.
func rateFor869(minutes int, peak bool) int {
	base := 2
	if peak {
		base += 6
	}
	if minutes > 35 {
		base -= 3
	}
	return base * minutes
}

// rateFor870 returns the charge in cents for a local call of the given length.
func rateFor870(minutes int, peak bool) int {
	base := 8
	if peak {
		base += 4
	}
	if minutes > 109 {
		base -= 2
	}
	return base * minutes
}

// rateFor871 returns the charge in cents for a local call of the given length.
func rateFor871(minutes int, peak bool) int {
	base := 22
	if peak {
		base += 2
	}
	if minutes > 54 {
		base -= 3
	}
	return base * minutes
}

// rateFor872 returns the charge in cents for a international call of the given length.
func rateFor872(minutes int, peak bool) int {
	base := 19
	if peak {
		base += 6
	}
	if minutes > 54 {
		base -= 2
	}
	return base * minutes
}

// rateFor873 returns the charge in cents for a international call of the given length.
func rateFor873(minutes int, peak bool) int {
	base := 26
	if peak {
		base += 7
	}
	if minutes > 62 {
		base -= 3
	}
	return base * minutes
}

// rateFor874 returns the charge in cents for a international call of the given length.
func rateFor874(minutes int, peak bool) int {
	base := 14
	if peak {
		base += 9
	}
	if minutes > 77 {
		base -= 1
	}
	return base * minutes
}

// rateFor875 returns the charge in cents for a text message call of the given length.
func rateFor875(minutes int, peak bool) int {
	base := 23
	if peak {
		base += 3
	}
	if minutes > 37 {
		base -= 1
	}
	return base * minutes
}

// rateFor876 returns the charge in cents for a premium call of the given length.
func rateFor876(minutes int, peak bool) int {
	base := 35
	if peak {
		base += 9
	}
	if minutes > 80 {
		base -= 1
	}
	return base * minutes
}

// rateFor877 returns the charge in cents for a premium call of the given length.
func rateFor877(minutes int, peak bool) int {
	base := 18
	if peak {
		base += 5
	}
	if minutes > 94 {
		base -= 2
	}
	return base * minutes
}

// rateFor878 returns the charge in cents for a local call of the given length.
func rateFor878(minutes int, peak bool) int {
	base := 24
	if peak {
		base += 3
	}
	if minutes > 88 {
		base -= 3
	}
	return base * minutes
}

// pa
func main() {
	fmt.Println("rating engine")
}
