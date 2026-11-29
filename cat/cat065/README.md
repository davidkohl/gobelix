# ASTERIX Category 065 - SDPS Service Status Reports

ASTERIX Category 065 according to EUROCONTROL-SPEC-0149-15 (Part 15),
edition 1.6 of 21/03/2023. An SDPS sends three message types: SDPS status,
end of batch, and service status report (§4.1).

## Data Items

| FRN | Data Item | Description | Format | Length | Reference |
|-----|-----------|-------------|--------|--------|-----------|
| 1  | I065/010 | Data Source Identifier | Fixed | 2 | §5.2.2, p. 10 |
| 2  | I065/000 | Message Type | Fixed | 1 | §5.2.1, p. 8 |
| 3  | I065/015 | Service Identification | Fixed | 1 | §5.2.3, p. 10 |
| 4  | I065/030 | Time of Message (LSB 1/128 s) | Fixed | 3 | §5.2.5, p. 11 |
| 5  | I065/020 | Batch Number | Fixed | 1 | §5.2.4, p. 11 |
| 6  | I065/040 | SDPS Configuration and Status | Fixed | 1 | §5.2.6, p. 12 |
| 7  | I065/050 | Service Status Report | Fixed | 1 | §5.2.7, p. 13 |
| 8-12 | - | Spare | - | - | §5.3, p. 14 |
| 13 | RE065 | Reserved Expansion Field | Explicit | 1+ | §5.3, p. 14 |
| 14 | SP065 | Special Purpose Field | Explicit | 1+ | §5.3, p. 14 |

## Presence per message type (§5.2.1, p. 9)

M mandatory, X never present. RE065 and SP065 are not in the table and are
optional. `UAP065.Validate` checks the table on encode and decode; a
message type other than 1-3 is an error, since the edition defines no
presence for it.

| Item | 1 SDPS Status | 2 End of Batch | 3 Service Status Report |
|------|---|---|---|
| I065/000, /010, /015, /030 | M | M | M |
| I065/020 | X | M | X |
| I065/040 | M | X | X |
| I065/050 | X | X | M |

## Notes

- I065/040 is one fixed octet: NOGO (bits 8/7), OVL, TSV, PSS (bits 4/3),
  STTN, and spare bit 1. Bit 1 is not an FX bit; it is ignored on decode
  (§4.3) and encoded as 0.
- I065/050 values 1-16 are defined; `Defined()` reports whether a value is
  one of them. Other values decode and encode unchanged.
- RE065 and SP065: LEN counts itself (Part 1 ed 3.1 §5.2.5.4-5). The
  CAT065 REF specification is not part of this implementation; RE065 keeps
  its octets opaque in `Data`.

## Usage

```go
u, _ := cat065.NewUAP(cat065.Version16)
db, _ := asterix.NewDataBlock(asterix.Cat065, u)
_ = db.EncodeRecord(map[string]asterix.DataItem{
    "I065/010": &common.DataSourceIdentifier{SAC: 25, SIC: 10},
    "I065/000": &v16.MessageType{Type: v16.MessageTypeSDPSStatus},
    "I065/015": &common.ServiceIdentification{Value: 7},
    "I065/030": &v16.TimeOfMessage{Time: 43200},
    "I065/040": &v16.SDPSConfigurationAndStatus{NOGO: v16.NOGOOperational, PSS: v16.PSSSDPS1Selected},
})
data, _ := db.Encode()

dec := asterix.NewDecoder(asterix.WithPreloadedUAPs(u))
block, _ := dec.Decode(data)
```
