package io.github.mp3cko.z407.core

import org.junit.Assert.assertEquals
import org.junit.Test

/** The same values as internal/protocol/protocol_test.go. */
class ProtocolTest {
    @Test
    fun commandBytes() {
        val cases = mapOf(
            "8405" to Protocol.HANDSHAKE,
            "8400" to Protocol.HANDSHAKE_ACK,
            "8000" to Protocol.BASS_UP,
            "8001" to Protocol.BASS_DOWN,
            "8002" to Protocol.VOLUME_UP,
            "8003" to Protocol.VOLUME_DOWN,
            "8004" to Protocol.PLAY_PAUSE,
            "8005" to Protocol.NEXT_TRACK,
            "8006" to Protocol.PREV_TRACK,
            "8101" to Protocol.INPUT_BLUETOOTH,
            "8102" to Protocol.INPUT_AUX,
            "8103" to Protocol.INPUT_USB,
            "8200" to Protocol.BLUETOOTH_PAIR,
            "8300" to Protocol.FACTORY_RESET,
        )
        for ((want, cmd) in cases) assertEquals(want, hex(cmd))
    }

    @Test
    fun notificationsAndUuids() {
        assertEquals("d40501", hex(Protocol.NOTIFY_HANDSHAKE))
        assertEquals("0000fdc2-0000-1000-8000-00805f9b34fb", Protocol.SERVICE_UUID)
        assertEquals("c2e758b9-0e78-41e0-b0cb-98a593193fc5", Protocol.COMMAND_UUID)
        assertEquals("b84ac9c6-29c5-46d4-bba1-9d534784330f", Protocol.RESPONSE_UUID)
    }

    /** Recorded from real speakers; cf0b and c102 do not tell the active input. */
    @Test
    fun inputNotifications() {
        val none = listOf("cf0b", "c102", "d40501", "d40004", "d400", "").associateWith { null }
        val ready = mapOf("d40001" to "bluetooth", "d40002" to "aux", "d40003" to "usb")
        val changed = mapOf("cf04" to "bluetooth", "cf05" to "aux", "cf06" to "usb")
        for (h in none.keys + ready.keys + changed.keys) {
            val data = h.chunked(2).map { it.toInt(16).toByte() }.toByteArray()
            assertEquals(h, ready[h], Protocol.readyInput(data))
            assertEquals(h, changed[h], Protocol.changedInput(data))
        }
    }
}
