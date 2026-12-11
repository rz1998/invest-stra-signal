/*
 *                                |~~~~~~~|
 *                                |       |
 *                                |       |
 *                                |       |
 *                                |       |
 *                                |       |
 *     |~.\\\_\~~~~~~~~~~~~~~xx~~~         ~~~~~~~~~~~~~~~~~~~~~/_//;~|
 *     |  \  o \_         ,XXXXX),                         _..-~ o /  |
 *     |    ~~\  ~-.     XXXXX`)))),                 _.--~~   .-~~~   |
 *      ~~~~~~~`\   ~\~~~XXX' _/ ';))     |~~~~~~..-~     _.-~ ~~~~~~~
 *               `\   ~~--`_\~\, ;;;\)__.---.~~~      _.-~
 *                 ~-.       `:;;/;; \          _..-~~
 *                    ~-._      `''        /-~-~
 *                        `\              /  /
 *                          |         ,   | |
 *                           |  '        /  |
 *                            \/;          |
 *                             ;;          |
 *                             `;   .       |
 *                             |~~~-----.....|
 *                            | \             \
 *                           | /\~~--...__    |
 *                           (|  `\       __-\|
 *                           ||    \_   /~    |
 *                           |)     \~-'      |
 *                            |      | \      '
 *                            |      |  \    :
 *                             \     |  |    |
 *                              |    )  (    )
 *                               \  /;  /\  |
 *                               |    |/   |
 *                               |    |   |
 *                                \  .'  ||
 *                                |  |  | |
 *                                (  | |  |
 *                                |   \ \ |
 *                                || o `.)|
 *                                |`\\) |
 *                                |       |
 *                                |       |
 *
 * @Author: rz1998 rz1998@126.com
 * @Date: 2023-07-11 14:13:25
 * @LastEditors: error: error: git config user.name & please set dead value or install git && error: git config user.email & please set dead value or install git & please set dead value or install git
 * @LastEditTime: 2024-06-19 05:37:28
 * @FilePath: /trade/home/rz1998/workspace/github.com/rz1998/invest/stra/signal/types/signalStra/types.go
 * @Description:
 *
 */

package signalStra

import (
	"fmt"

	investBasic "github.com/rz1998/invest-basic"
)

type SSignalShort struct {
	Date       string `json:"date"`
	UniqueCode string `json:"uniqueCode"`
	IsShort    bool   `json:"isShort"`
	IsLong     bool   `json:"isLong"`
}

type SSignalStra struct {
	// 策略名（必填）
	NameStra string `json:"nameStra,omitempty"`
	// 信号产生时间（选填）
	TimeSignalCreated int64 `json:"timeSignalCreated,omitempty"`
	// 信号建议下单时间（选填）
	TimeSignalSuggested int64 `json:"timeSignalSuggested,omitempty"`
	// 信号对应证券（必填）
	UniqueCode string `json:"uniqueCode,omitempty"`
	// 交易方向 1买；2卖（必填）
	TradeDir investBasic.EDirTrade `json:"tradeDir"`
	// 信号类型（选填）
	TypeSignal int `json:"typeSignal,omitempty"`
	// 仓位 比如：半仓0.5，全仓1（选填，不填时平均分配）
	Priority float64 `json:"priority,omitempty"`
	// 下单价格（必填）
	Price int64 `json:"price,omitempty"`
	// 下单数量（选填）
	Vol int64 `json:"vol,omitempty"`
}

func (signal *SSignalStra) String() string {
	return fmt.Sprintf("%s,%d,%d,%s,%d,%d,%f,%d,%d",
		signal.NameStra, signal.TimeSignalCreated, signal.TimeSignalSuggested,
		signal.UniqueCode, signal.TradeDir, signal.TypeSignal, signal.Priority, signal.Price, signal.Vol)
}

func (signal *SSignalStra) Title() string {
	return fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s",
		"nameStra", "timeSignalCreated", "timeSignalSuggested",
		"uniqueCode", "tradeDir", "typeSignal", "priority", "price", "vol")
}
