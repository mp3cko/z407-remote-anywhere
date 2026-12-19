package io.github.mp3cko.z407.core

/**
 * Logitech Z407 BLE protocol constants. Keep in step with
 * internal/protocol/protocol.go, the single source of these values.
 * Based on https://github.com/freundTech/logi-z407-reverse-engineering
 */
object Protocol {
    const val SERVICE_UUID = "0000fdc2-0000-1000-8000-00805f9b34fb"
    const val COMMAND_UUID = "c2e758b9-0e78-41e0-b0cb-98a593193fc5"
    const val RESPONSE_UUID = "b84ac9c6-29c5-46d4-bba1-9d534784330f"

    val HANDSHAKE = bytes(0x84, 0x05) // first step of the handshake
    val HANDSHAKE_ACK = bytes(0x84, 0x00) // second step, answers NOTIFY_HANDSHAKE
    val BASS_UP = bytes(0x80, 0x00)
    val BASS_DOWN = bytes(0x80, 0x01)
    val VOLUME_UP = bytes(0x80, 0x02)
    val VOLUME_DOWN = bytes(0x80, 0x03)
    val PLAY_PAUSE = bytes(0x80, 0x04)
    val NEXT_TRACK = bytes(0x80, 0x05)
    val PREV_TRACK = bytes(0x80, 0x06)
    val INPUT_BLUETOOTH = bytes(0x81, 0x01)
    val INPUT_AUX = bytes(0x81, 0x02)
    val INPUT_USB = bytes(0x81, 0x03)
    val BLUETOOTH_PAIR = bytes(0x82, 0x00)
    val FACTORY_RESET = bytes(0x83, 0x00)

    /**
     * The speaker's answer to HANDSHAKE, sent on RESPONSE_UUID like all its
     * notifications. Without a HANDSHAKE_ACK it soon disconnects.
     */
    val NOTIFY_HANDSHAKE = bytes(0xd4, 0x05, 0x01)

    /** The inputs of the speakers, as the HTTP API names them. */
    const val BLUETOOTH = "bluetooth"
    const val AUX = "aux"
    const val USB = "usb"

    /** The active input named by the notification that ends the handshake (d4 00 xx); null for any other. */
    fun readyInput(data: ByteArray): String? = when (hex(data)) {
        "d40001" -> BLUETOOTH
        "d40002" -> AUX
        "d40003" -> USB
        else -> null
    }

    /** The input named by the notification that the speakers switched to it (cf xx); null for any other. */
    fun changedInput(data: ByteArray): String? = when (hex(data)) {
        "cf04" -> BLUETOOTH
        "cf05" -> AUX
        "cf06" -> USB
        else -> null
    }

    private fun bytes(vararg b: Int) = ByteArray(b.size) { b[it].toByte() }
}
