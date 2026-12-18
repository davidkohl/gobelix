# ASTERIX Category 019 - Multilateration System Status Messages

Edition 1.3 (EUROCONTROL SUR.ET1.ST05.2000-STD-18-02, December 2010).

| FRN | Data Item | Description                           | Format     | Length |
|-----|-----------|---------------------------------------|------------|--------|
| 1   | I019/010  | Data Source Identifier                | Fixed      | 2      |
| 2   | I019/000  | Message Type (1 start of update cycle, 2 periodic, 3 event) | Fixed | 1 |
| 3   | I019/140  | Time of Day (1/128 s)                 | Fixed      | 3      |
| 4   | I019/550  | System Status (NOGO, OVL, TSV, TTF)   | Fixed      | 1      |
| 5   | I019/551  | Tracking Processor Detailed Status    | Fixed      | 1      |
| 6   | I019/552  | Remote Sensor Detailed Status         | Repetitive | 1+2n   |
| 7   | I019/553  | Reference Transponder Detailed Status | Extended   | 1+     |
| 8   | I019/600  | Position of the MLT Reference Point (180/2^30 deg) | Fixed | 8 |
| 9   | I019/610  | Height of the Reference Point (0.25 m) | Fixed     | 2      |
| 10  | I019/620  | WGS-84 Undulation (1 m)               | Fixed      | 1      |
| 13  | RE019     | Reserved Expansion Field              | Explicit   | 1+     |
| 14  | SP019     | Special Purpose Field                 | Explicit   | 1+     |

```go
uap, _ := cat019.NewUAP(cat019.LatestVersion())
decoder := asterix.NewDecoder(asterix.WithPreloadedUAPs(uap))
```
