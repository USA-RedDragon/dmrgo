// Package dmrgo decodes and encodes DMR (Digital Mobile Radio) bursts and
// PDUs. This package holds only the module overview. The code is in the
// packages listed below. (ETSI TS 102 361 parts 1 to 4)
//
// # Getting started
//
// A DMR burst is 264 bits (33 bytes). Decode one with
// layer2.NewBurstFromBytes:
//
//	burst, err := layer2.NewBurstFromBytes(raw)
//	if err != nil {
//		return err
//	}
//	if err := burst.FEC.Aggregate().Err(); err != nil {
//		return err
//	}
//	if lc, ok := burst.Data.(*pdu.FullLinkControl); ok {
//		target, source, _ := lc.Addresses()
//		fmt.Println(source, target)
//	}
//
// An FEC or CRC failure is not an error of NewBurstFromBytes. Burst.FEC
// reports it, and Burst.Data still holds the decoded PDU. Err on a
// fec.Result, such as burst.FEC.Aggregate().Err(), gives
// fec.ErrUncorrectable for it.
//
// Burst.Encode writes a decoded burst back to 33 bytes, unchanged until its
// fields change. Burst.Data is a layer2.Data: a PDU whose DataType must match
// SlotType.DataType. For a Full LC that is its BurstDataType, which selects
// the RS(12,9) mask.
//
// layer2.RawBurst reads and writes single fields of a 33-byte burst in place,
// without a full decode: the SYNC pattern, slot type, BPTC, rate 3/4 and rate
// 1 payloads, EMB, embedded data and voice slots.
//
// After construction (NewBurstFromBytes, NewVoiceTransmitter, framer.New,
// packet.NewAssembler and the like), the hot path allocates nothing: decode,
// encode, build, receive and assemble calls, with gc and with TinyGo at the
// default stack size of a microcontroller target. On TinyGo a value that
// the caller passes by pointer, such as the Data of layer2.BuildBurst, the
// Packet of packet.AppendBursts, the options of
// layer2.VoiceTransmitter.Reset or a block for packet.Assembler.Add, must
// not be a local variable of the caller: TinyGo moves such a local to the
// heap, 12 to 96 bytes per call. Keep it in a package-level variable or in
// a struct allocated once:
//
//	var lc pdu.FullLinkControl // not a local of send
//
//	func send() (layer2.RawBurst, error) {
//		return layer2.BuildBurst(&lc, 1, layer2.SyncSourceBS)
//	}
//
// Errors are static values, so a call that fails does not allocate either. A call that returns a fresh
// slice or string allocates it, and its doc states this. Each has a form that
// writes into storage of the caller, such as the Append forms. A
// layer2.Burst keeps its decoded Data until the next decode into it, so it
// must not be copied after its first decode. docs/concepts/allocation.md lists
// every place where the library can allocate, and the tests in
// internal/allocgate and internal/allocs check it.
//
// The PDUs of package pdu decode with pdu.DecodeX and encode with the Encode
// method of the PDU. A PDU with its own FEC or CRC, such as a CSBK, Full LC,
// data header or slot type, reports the result in its FEC field.
//
// Optional values follow one rule. A field of a config or options struct
// that can be left unset is a pointer, where nil means unset, such as
// layer2.DecodeOptions.ColorCode, or a value whose zero means the default
// that its doc gives. Where a doc states it, a negative duration turns a
// timer off. A value of a result that can be missing has a HasX bool beside
// it, such as layer2.Hint.HasDataType and location.Fix.HasAltitude.
//
// A machine, Burst, Assembler, Builder or Codec of the library is not safe
// for concurrent use: use each from one goroutine at a time. A constructor
// or method keeps a copy of each slice of the caller that it keeps, such as
// a password or a payload. It keeps a pointer, func or interface of a config
// as it is, such as a Scratch burst, a trunk.Authenticator or a dvsi.Port.
// A decoder that returns a slice field, such as ip.Decode, returns a view of
// its input, and its doc states this.
//
// Every field of bits that the library takes or returns is packed in bytes
// in transmit order: the first bit on air is the most significant bit of
// byte 0. A 264-bit burst is a [33]byte, a 96-bit PDU a [12]byte and a
// 72-bit vocoder slot a [9]byte. When a field is not a whole number of
// bytes, the low bits of the last byte are padding: a decode ignores them
// and an encode sets them to 0. An encoder that takes such a field, such as
// CACH.Encode, UnifiedSingleBlockData.Encode or vocoder.EncodeAMBE72,
// returns a *FieldRangeError when a padding bit is set, as it does for a
// value that does not fit its bits. So do the setters, which then change
// nothing, the SetAddresses methods for an address over 24 bits, and the
// functions and getters that read a value of a fixed width, such as
// pdu.AddressHash, SysCode.Unpack14 and ShortLCCSysParms.NetID.
//
// # Packages
//
// Air interface, layers 2 and 3:
//
//   - enums: the enumerated information elements, such as data types, SYNC
//     patterns, FLCO, FID and color codes.
//   - constants: the timers and constants of the Annexes of ETSI TS 102 361.
//   - fec: the FEC result that decoders return, and ErrUncorrectable.
//   - layer2: bursts, the byte-level RawBurst, the embedded LC, CACH and
//     Short LC, the Reverse Channel, and the voice superframe transmitter
//     and receiver.
//   - layer2/pdu: the layer 2 PDUs (CSBK, Full LC, Short LC, data headers,
//     MBC, PI header, slot type, EMB and data blocks) and their byte-level
//     editors.
//   - layer2/packet: segmentation and reassembly of data packets, with
//     confirmed delivery and response packets.
//   - layer2/framer: finds bursts in a demodulated bit stream.
//   - layer3: the layer 3 information elements that PDUs carry, such as
//     service options and channel definitions.
//
// Services of a channel and of a site:
//
//   - voice: the voice calls of one logical channel: a Receiver that turns
//     bursts into call events, and a Transmitter.
//   - data: data calls on one logical channel: a Receiver that delivers
//     packets and answers confirmed ones, and a Sender with channel access
//     and retries.
//   - csbk: the CSBK services of one logical channel, without I/O: a
//     request with its answer and retries, the answers of a radio,
//     Pre_CSBKs and the wakeup of a BS.
//   - bs: the base station of a two-slot carrier: a repeater, a hotspot or
//     the slot arbiter of a network server.
//   - trunk: the Tier III channel tables, a Follower that follows the
//     calls of a trunked site, an MS that registers and makes calls, and a
//     TSCC that runs a single site.
//   - trunk/trunkauth: the answer of an MS to the authentication challenge
//     of a TSCC.
//
// Applications in data packets:
//
//   - ip: the IPv4 and UDP headers of data packets, and the compressed
//     UDP/IPv4 header.
//   - sms: text messages in every format that radios use.
//   - shortdata: the text of the short data service, in the coding that its
//     DD format names.
//   - location: positions in every format that radios report, and the
//     NMEA position report of AnyTone radios to send.
//   - lip: the ETSI Location Information Protocol that a UDT carries in
//     the LIP format.
//   - nmea: the NMEA 0183 RMC sentence that radios send as a position
//     report in a data packet, to read and to write.
//   - mototrbo/ars, mototrbo/lrrp, mototrbo/tms: the MOTOTRBO registration,
//     location and text message services.
//   - hytera/hdap: the Hytera DMR Application Protocol (HDAP) with its
//     radio registration, location and text message services.
//
// Networks and modems:
//
//   - transport/dmrd: the protocols of the 53-octet DMRD packet: the MMDVM
//     network protocol, the HomeBrew Repeater Protocol, the MMDVMHost to
//     DMRGateway link and OpenBridge.
//   - transport/dmrd/dmrdauth: the login token of transport/dmrd and the
//     signatures of OpenBridge.
//   - transport/dmrd/dmrdsession: the login, keepalive and OpenBridge
//     sessions of transport/dmrd, without I/O.
//   - transport/ipsc: Motorola IP Site Connect.
//   - transport/ipsc/ipscauth: the authentication trailer of IPSC packets.
//   - transport/ipsc/ipscsession: the registration, keepalive and peer list
//     of IPSC, without I/O.
//   - transport/hytera: Hytera IP Multi-Site Connect.
//   - transport/mmdvm: the serial protocol of an MMDVM modem.
//
// Radio and voice:
//
//   - rf: a receiver that recovers bursts from the I/Q samples of a
//     software radio.
//   - cmd/dmrrf: a command that writes DMR test transmissions as I/Q or FM
//     modulator audio and decodes DMR from I/Q or discriminator audio.
//   - vocoder: the Codec interface and the AMBE+2 FEC of a voice slot.
//   - vocoder/codec2: a Codec2 Codec (libcodec2 in WebAssembly, or the
//     system libcodec2 with -tags codec2native).
//   - vocoder/dvsi: the packet protocol of the DVSI AMBE-3000R and
//     AMBE-3003 chips, and a Codec with such a chip.
//   - privacy: opt-in privacy: the algorithm and key ID of an encrypted
//     call or data packet, ARC4, AES and Basic Privacy keystreams for the
//     AMBE+2 frames of a voice.Receiver and a voice.Transmitter, and ARC4
//     for the packets of a data.Receiver.
//
// The C API of the library, libdmrgo, is in v2/capi, a module of its own.
// It has an ABI number of its own; the README gives its version rules.
//
// # State machines
//
// The machines of bs, csbk, data, trunk and voice have no I/O and share one
// method set. Each method takes the time now, on a monotonic clock that the
// caller picks, and appends its outputs to the slice dst of the caller:
//
//   - Burst(now, raw, h, dst) decodes the RawBurst raw with the data in
//     the layer2.Hint h. A nil raw is a transport frame without a
//     burst: only h applies.
//   - Decoded(now, b, h, dst) takes a burst that the caller decoded once,
//     so that one burst can feed several machines.
//   - Lost(now, dst) reports the loss of the signal. A machine that only
//     sends runs Tick.
//   - Tick(now, dst) runs what is due at now, and Deadline reports when the
//     next Tick is due. A Tick before Deadline does nothing.
//   - State reports the state, and Reset ends the work without an output.
//
// Three machines differ. bs.Repeater runs both slots: it calls Burst
// Inbound, and its Inbound, Decoded and Lost also take the source of the
// burst, and Lost the slot. The trunk Follower, MS and CapacityPlusFollower
// also take the CACH in Burst and Decoded. trunk.TSCC runs a whole site and
// has only Inbound, which also takes the carrier, Tick and Deadline.
//
// A machine whose Tick sends bursts at their Due time has a Lead in its
// config: Tick emits a burst that long before its Due time, so that a
// transmit FIFO can be filled ahead, and Deadline is Due minus Lead. The
// Hint of each burst that a machine sends carries its slot, and the Call of
// the Output carries the addresses and group flag of the call, as a
// gateway puts them in a packet: dmrd.Data.SetCallHint and
// hytera.Frame.SetCallHint take both. A zero machine does nothing: its
// methods that start work return ErrZeroValue. Make it with its
// constructor.
//
// # Errors
//
// No function or method of the library panics on its input. A method
// called on a nil pointer does nothing: it returns ErrNilReceiver where it
// returns an error, dst unchanged where it appends to dst, "<nil>" from
// String and Error, and zero values otherwise.
//
// These errors can be matched with errors.Is. Each is a static value.
//
//   - ErrNilReceiver: a method was called on a nil pointer.
//   - ErrNilArgument: a function or method got a nil pointer, func or
//     interface argument that it needs.
//   - ErrZeroValue: a method that starts work, such as Start, Request or
//     Send, was called on a zero state machine. The other methods of a zero
//     machine do nothing.
//   - fec.ErrUncorrectable: an FEC or CRC check failed. It is wrapped by
//     layer2.ErrEmbeddedLCUncorrectable, packet.ErrMessageCRC and
//     packet.ErrBlocksMissing, which layer2.VoiceReceiver and
//     packet.Assembler return together with what they decoded, and by
//     packet.ErrHeaderCRC, which packet.Assembler returns for a data header
//     that it drops.
//   - layer2.ErrReservedDataType, layer2.ErrColorCodeMismatch: returned by
//     the burst decoders.
//   - layer2.ErrVoiceTerminated, layer2.ErrEmbeddedLCSequence,
//     layer2.ErrShortLCSequence: returned by the voice transmitter and
//     receiver and the Short LC assembler.
//   - layer2.ErrDataType, layer2.ErrSyncSource, layer2.ErrVoicePosition:
//     returned, some wrapped, by the burst builders and by the SetHint and
//     SetRawBurst methods of the transports for a data type, sync source or
//     voice position that the call cannot take.
//   - layer2.ErrKind, layer2.ErrSyncPattern: returned wrapped by the burst
//     decoders, Burst.Encode and RawBurst.SetSync, and ErrKind by the
//     SetHint and SetRawBurst methods of the transports, for a burst kind
//     or SYNC pattern that the call cannot take.
//   - packet.ErrNoHeader, packet.ErrRateChange, packet.ErrRate,
//     packet.ErrFormat, packet.ErrTooLong, packet.ErrNoRoom,
//     packet.ErrResponseData, packet.ErrUnexpectedRetry,
//     packet.ErrNoFirstTry, packet.ErrNoRetryBlocks, packet.ErrPadNibble:
//     returned by packet segmentation, reassembly and UDT packet building.
//   - pdu.ErrTalkerAliasIncomplete, pdu.ErrTalkerAliasLength,
//     pdu.ErrTalkerAliasInvalidUTF8, pdu.ErrTalkerAliasCharacter: returned
//     by the talker alias functions.
//   - pdu.ErrCapacityPlusSequence, pdu.ErrCapacityPlusIncomplete: returned
//     by the Capacity Plus site status assembler.
//   - pdu.ErrNoAddresses: returned by the SetAddresses methods for a PDU
//     without address fields.
//   - pdu.ErrNoGroupFlag: returned by the SetGroup methods for a PDU
//     without a group or individual flag.
//   - pdu.ErrWrongOpcode: returned by a SetX method that takes the opcode
//     when the opcode does not select the payload X.
//   - pdu.ErrNoFullLCMask: returned by FullLinkControl.Encode and
//     LCBytes.Codeword for a data type without an RS(12,9) Full LC mask.
//   - pdu.ErrNoBlockCRC: returned wrapped by pdu.Seal for a data type
//     without a Full LC mask or a single-block CRC-CCITT.
//   - pdu.ErrNoServiceOptions: returned by LCBytes.SetServiceOptions for an
//     LC without a Service Options field.
//   - voice.ErrBusy, voice.ErrQueueFull, voice.ErrNotActive,
//     voice.ErrTimedOut: returned by voice.Transmitter.
//   - voice.ErrInterruptBusy: returned by voice.Interrupter.Interrupt while
//     a request runs.
//   - privacy.ErrKeysFull, privacy.ErrNotStarted: returned by
//     privacy.Receiver.AddKey and privacy.Transmitter.Output.
//   - privacy.ErrAmateur: returned by privacy.NewTransmitter for the
//     amateur service, which forbids encryption.
//   - privacy.ErrDataAlgorithm: returned by privacy.Transmitter.Data for a
//     key other than ARC4.
//   - data.ErrBusy: returned by data.Sender.Send while a message is in
//     progress.
//   - csbk.ErrBusy, csbk.ErrNoAddresses: returned by the requests of the
//     csbk machines.
//   - bs.ErrSlot: returned for a slot other than 1 or 2.
//   - trunk.ErrChannelNumber, trunk.ErrPlanFull, trunk.ErrBusy,
//     trunk.ErrNotOnControl, trunk.ErrNotRegistered, trunk.ErrStunned,
//     trunk.ErrNoCall: returned by the channel tables and the requests of
//     the trunk machines.
//   - trunk.ErrUDTFormat, trunk.ErrUDTLength, trunk.ErrUDTCharacter:
//     returned for the appended data of a UDT.
//   - ip.ErrShort, ip.ErrLength, ip.ErrVersion, ip.ErrProtocol,
//     ip.ErrFragment, ip.ErrSAP, ip.ErrChecksum: returned by the ip
//     decoders.
//   - ip.ErrNoICMP: returned by ip.AppendICMPPacket for a packet that must
//     not get an ICMP error message.
//   - sms.ErrShort, sms.ErrLength, sms.ErrSignature, sms.ErrNotText,
//     sms.ErrFormat, sms.ErrTextLength: returned by package sms, which also returns the errors
//     of the ip, tms and shortdata packages.
//   - shortdata.ErrShort, shortdata.ErrLength, shortdata.ErrFormat,
//     shortdata.ErrCharacter: returned by package shortdata.
//   - location.ErrNoFix, location.ErrNoPosition: returned for a packet
//     that is not a location report, and with the Fix for a report
//     without a position. Package location also returns the errors of the
//     ip, lrrp, nmea and hdap packages.
//   - location.ErrFormat: returned by location.AppendPacket for a Fix in a
//     format that it does not send.
//   - lip.ErrShort, lip.ErrPDUType, lip.ErrShape, lip.ErrTimeType,
//     lip.ErrElement: returned by the LIP decoders and encoders.
//   - nmea.ErrSentence, nmea.ErrChecksum, nmea.ErrField: returned by
//     nmea.ParseRMC, and nmea.ErrField by nmea.AppendRMC.
//   - ars.ErrShort, ars.ErrLength, tms.ErrShort, tms.ErrLength,
//     lrrp.ErrShort, lrrp.ErrLength, lrrp.ErrToken, lrrp.ErrVarint:
//     returned by the MOTOTRBO decoders.
//   - lrrp.ErrRequestID, lrrp.ErrInterval: returned by the LRRP request
//     builders and Subscription.Start for a request ID or an interval that
//     they cannot send.
//   - hdap.ErrShort, hdap.ErrLength, hdap.ErrSignature, hdap.ErrText:
//     returned by the HDAP decoders.
//   - dmrd.ErrShort, dmrd.ErrLength, dmrd.ErrSignature, dmrd.ErrText,
//     dmrd.ErrCommand: returned by the transport/dmrd decoders.
//   - ipsc.ErrShort, ipsc.ErrLength, ipsc.ErrCommand: returned by the
//     transport/ipsc decoders.
//   - hytera.ErrShort, hytera.ErrLength, hytera.ErrSignature,
//     hytera.ErrCode: returned by the transport/hytera decoders.
//   - mmdvm.ErrShort, mmdvm.ErrLength, mmdvm.ErrCommand: returned by the
//     transport/mmdvm decoders.
//   - rf.ErrNotSetUp: returned by Write and Flush of a receiver or
//     transmitter that neither its constructor nor Init set up.
//     rf.ErrNilBurst: returned by Monitor.Burst for a nil Monitor or Burst.
//     rf.ErrBurstOrder: returned by Write of a transmitter for a burst
//     that it does not accept. rf.ErrBurstService and rf.ErrTxTimeout
//     belonged to the license-free service and are no longer returned.
//   - codec2.ErrUnavailable, codec2.ErrUnsupportedMode,
//     codec2.ErrFrameLength, codec2.ErrClosed: returned by the Codec2
//     Codec; codec2.ErrNotWASM: returned by codec2.NewModule in a build
//     without the WebAssembly backend.
//   - dvsi.ErrIncomplete, dvsi.ErrStart, dvsi.ErrType, dvsi.ErrLength,
//     dvsi.ErrParity, dvsi.ErrField, dvsi.ErrChannel, dvsi.ErrSamples,
//     dvsi.ErrBits, dvsi.ErrStatus, dvsi.ErrSpeechFormat, dvsi.ErrTimeout,
//     dvsi.ErrPort, dvsi.ErrClosed: returned by the DVSI packet parser and
//     Codec.
//
// The packages dmrdauth and ipscauth export no errors. dmrdauth returns
// errors that wrap dmrd.ErrCommand for a dialect or packet that it does not
// take, and ipscauth.ParseKey a *FieldRangeError for a key that is not up
// to 40 hex digits.
//
// These error types can be matched with errors.As:
//
//   - *FieldRangeError: an encoder, setter, getter or function got a value
//     that does not fit in its bits, or a field with a padding bit set.
//     enums.NewColorCode returns it for a value over 15.
//   - *ConfigError: a constructor, or a machine method of bs, csbk, data,
//     rf, trunk or voice, got a config, option or argument field out of
//     range. Type names the package, such as "trunk" or "dmrdsession".
//
// # More
//
// docs/reference/examples.md lists the example programs and
// docs/reference/etsi.md the ETSI coverage of each clause:
// https://github.com/USA-RedDragon/dmrgo.
package dmrgo
