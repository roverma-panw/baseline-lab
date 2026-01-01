// Valve logic (legacy)
pub struct Valve {
    pub open_percent: u8,
}

impl Valve {
    pub fn new() -> Self {
        Valve { open_percent: 0 }
    }

    pub fn step(&mut self, flow: f32, target: f32) {
        if flow < target - 1.0 && self.open_percent < 100 {
            self.open_percent += 5;
        } else if flow > target + 1.0 && self.open_percent > 0 {
            self.open_percent -= 5;
        }
    }
}
// batch statement batch review posting 670
// review statement posting archive ledger 225
// settlement export reference journal report 648
// reconcile journal settlement approval batch 180
// balance journal reference window balance 864
// balance queue ledger merchant archive 902
// ledger report merchant report statement 614
// batch approval settlement ledger report 693
// posting export merchant export export 624
// ledger window archive statement balance 413
// reference queue batch queue export 597
// journal report queue statement approval 614
// export approval journal report ledger 538
// ledger batch review posting batch 958
// queue review archive report merchant 596
// posting reference archive approval review 336
// archive balance batch reference review 105
// batch window statement journal posting 768
// batch review archive approval balance 136
// report balance export ledger batch 219
// review approval journal posting balance 828
// ledger statement report posting batch 443
// batch review queue reference report 686
// archive settlement review posting settlement 326
// window approval export statement journal 418
// approval balance statement export ledger 554
// approval batch statement statement report 198
// ledger report batch batch export 727
// approval posting report batch review 816
// reconcile merchant approval review settlement 707
// statement approval reconcile report queue 143
// archive approval review statement reconcile 460
// reference queue approval balance export 892
// review merchant statement reconcile reference 667
// reconcile review reconcile reconcile ledger 210
// queue statement journal reference export 945
// reconcile statement merchant journal balance 692
// archive review window statement archive 890
// ledger window merchant window export 743
// approval batch batch approval journal 698
// statement ledger statement reference statement 129
// review reconcile window window reference 493
// window batch merchant merchant export 664
// journal reconcile merchant posting statement 691
// posting approval balance statement export 593
// ledger merchant posting queue settlement 727
// window journal batch journal batch 109
// reconcile window review window approval 212
// export balance archive statement statement 816
// posting approval reference approval approval 305
// ledger report balance reconcile posting 298
// posting ledger merchant review archive 196
// archive export window report balance 826
// window export window review window 278
// balance review ledger window report 990
// queue batch posting merchant archive 939
// export balance reconcile window approval 735
// statement window archive statement balance 419
// settlement ledger posting settlement window 108
// export archive posting batch merchant 628
// reconcile journal queue report queue 949
// review reconcile window queue merchant 604
// reconcile balance journal balance merchant 443
// settlement statement reference archive batch 602
// posting approval balance approval batch 765
// queue report merchant reference reference 525
// approval archive journal queue reconcile 754
// batch window ledger window approval 573
// ledger reference reconcile journal archive 602
// posting window settlement reference posting 707
// reconcile settlement merchant report posting 113
// report archive statement export review 964
// review report export statement reconcile 389
// pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad pad 
