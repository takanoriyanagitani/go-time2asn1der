#!/bin/sh

wsm="./time2asn1der.wasm"

der2jer_py() {
	printf '\x18\x0f20260515095025Z' |
		xxd -ps |
		python3 \
			-m asn1tools \
			convert \
			-i der \
			-o jer \
			./gtime.asn \
			GTime \
			-
}

jer2der_py() {
	printf '"20260515094526"' |
		xxd -ps |
		python3 -m asn1tools \
			convert \
			-i jer \
			-o der \
			./gtime.asn \
			GTime \
			- |
		xxd -r -ps |
		fq -d asn1_ber
}

echo convert to generalized time
wasmtime run "${wsm}" \
	-time='2026-05-15T01:09:21Z' \
	-method='generalized' |
	fq -d asn1_ber
echo

echo convert to utc time
wasmtime run "${wsm}" \
	-time='2026-05-15T01:09:21Z' \
	-method='utc' |
	fq -d asn1_ber
