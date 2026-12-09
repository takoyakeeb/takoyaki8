package main

// キーコード。tinykeemap の docs/protocol.md と同じ値を使う。
// 下位8bitは USB HID Usage ID(QMKの基本キーコードと同じ)。
// 名前もQMKに合わせてある(KC_A など)。必要になったら足していく。
const (
	KC_NO          uint16 = 0x0000 // 何もしない
	KC_TRANSPARENT uint16 = 0x0001 // 透過(下のレイヤーの設定を使う)
	KC_A           uint16 = 0x0004
	KC_B           uint16 = 0x0005
	KC_C           uint16 = 0x0006
	KC_D           uint16 = 0x0007
	KC_E           uint16 = 0x0008
	KC_F           uint16 = 0x0009
	KC_G           uint16 = 0x000A
	KC_H           uint16 = 0x000B

	// 初期キーマップで使う、そのほかの基本キー(値は USB HID Usage ID)
	KC_M     uint16 = 0x0010
	KC_P     uint16 = 0x0013
	KC_V     uint16 = 0x0019
	KC_X     uint16 = 0x001B
	KC_Z     uint16 = 0x001D
	KC_1     uint16 = 0x001E
	KC_2     uint16 = 0x001F
	KC_3     uint16 = 0x0020
	KC_4     uint16 = 0x0021
	KC_5     uint16 = 0x0022
	KC_6     uint16 = 0x0023
	KC_7     uint16 = 0x0024
	KC_8     uint16 = 0x0025
	KC_TAB   uint16 = 0x002B
	KC_F11   uint16 = 0x0044
	KC_RIGHT uint16 = 0x004F // →
	KC_LEFT  uint16 = 0x0050 // ←
	KC_DOWN  uint16 = 0x0051 // ↓
	KC_UP    uint16 = 0x0052 // ↑

	// 修飾キー付きのキーコードを作るための印。基本キーと「|」(ビットの OR)で組み合わせる。
	// 例: ⌘+Tab = MOD_LGUI | KC_TAB(= 0x082B)。複数の修飾キーも | でつなげる。
	// 値は hid.go の decodeKey と同じ(ビット8〜11が Ctrl / Shift / Alt / GUI。左側)。
	MOD_LCTL uint16 = 0x0100 // 左 Ctrl
	MOD_LSFT uint16 = 0x0200 // 左 Shift
	MOD_LALT uint16 = 0x0400 // 左 Alt(Mac の option)
	MOD_LGUI uint16 = 0x0800 // 左 GUI(Mac の ⌘ / Windows キー)

	// 修飾キー単体(USB HID Usage ID の 0xE0〜0xE7。並びは hid.go の modifierKeys と同じにすること)
	KC_LCTL uint16 = 0x00E0 // 左 Ctrl
	KC_LSFT uint16 = 0x00E1 // 左 Shift
	KC_LALT uint16 = 0x00E2 // 左 Alt
	KC_LGUI uint16 = 0x00E3 // 左 GUI(Windowsキー / Superキー)
	KC_RCTL uint16 = 0x00E4 // 右 Ctrl
	KC_RSFT uint16 = 0x00E5 // 右 Shift
	KC_RALT uint16 = 0x00E6 // 右 Alt
	KC_RGUI uint16 = 0x00E7 // 右 GUI

	// レイヤー切り替え(QMK の現行の値。TO(n) = 0x5200 + n、MO(n) = 0x5220 + n、TG(n) = 0x5260 + n。例: MO(1) = 0x5221)
	QK_TO           uint16 = 0x5200 // TO(n): 切り替えで有効にしているレイヤーを、n だけにする(n は下位5bit)
	QK_MOMENTARY    uint16 = 0x5220 // MO(n): 押している間だけレイヤー n を有効にする(n は下位5bit)
	QK_TOGGLE_LAYER uint16 = 0x5260 // TG(n): 押すたびにレイヤー n の有効・無効を切り替える(n は下位5bit)
	QK_LAYER_MASK   uint16 = 0x001F // レイヤー切り替えの keycode から、レイヤー番号 n だけを取り出すための印(下位5bit)

	// 次・前のレイヤー(takoyaki8 独自。QMK の「キーボード専用」の範囲 QK_KB = 0x7E00〜0x7E3F の先頭2つ。QK_KB_0・QK_KB_1)。
	// 土台のレイヤーを1つ進める・戻す。動きは layer.go(段階4b)。
	QK_LAYER_NEXT uint16 = 0x7E00 // 次のレイヤー
	QK_LAYER_PREV uint16 = 0x7E01 // 前のレイヤー
)
