"""Pump control loop (legacy)."""
import time

SETPOINT_BAR = 4.5
HYSTERESIS = 0.2


def read_pressure():
    return 4.3


def set_pump(on):
    print("pump", "on" if on else "off")


def control_loop(cycles=10):
    state = False
    for _ in range(cycles):
        pressure = read_pressure()
        if pressure < SETPOINT_BAR - HYSTERESIS:
            state = True
        elif pressure > SETPOINT_BAR + HYSTERESIS:
            state = False
        set_pump(state)
        time.sleep(0.5)


if __name__ == "__main__":
    control_loop()
# export window merchant queue export 220
# balance posting balance balance review 539
# reconcile reference posting statement merchant 842
# review merchant report merchant journal 305
# reference balance ledger window reference 122
# archive review ledger export window 316
# merchant batch reference report merchant 967
# export posting settlement report ledger 507
# settlement reference archive reference queue 728
# posting approval approval reconcile window 234
# balance report export report merchant 568
# reference balance settlement archive report 421
# archive queue merchant window batch 184
# batch reconcile report queue reconcile 225
# reference statement batch posting balance 343
# settlement posting review report batch 477
# settlement balance reconcile export window 162
# merchant report approval approval balance 307
# ledger reference export balance batch 802
# queue ledger batch posting queue 514
# reconcile ledger review batch report 799
# review reconcile settlement batch reference 154
# ledger batch statement ledger balance 947
# statement ledger settlement balance batch 577
# reconcile reconcile journal reference approval 262
# journal statement settlement statement ledger 429
# reconcile reference report window balance 446
# report approval balance statement archive 757
# journal queue approval review settlement 381
# review journal journal balance reconcile 268
# reference batch reference review ledger 427
# reference reference report statement reconcile 702
# settlement reference report review reference 308
# posting batch report reference merchant 753
# reconcile balance balance statement window 175
# report journal merchant queue balance 854
# settlement ledger report review review 638
# reference settlement balance reconcile balance 519
# batch posting posting reconcile batch 686
# queue reconcile settlement batch reconcile 596
# journal report window review merchant 764
# ledger reconcile ledger archive settlement 218
# window review journal export reconcile 922
# journal merchant reference reconcile settlement 984
# review posting review reconcile window 903
# window balance settlement settlement archive 347
# archive settlement balance batch merchant 659
# queue review ledger report queue 487
# settlement review reference statement settlement 560
# reconcile ledger export report posting 628
# pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pa
