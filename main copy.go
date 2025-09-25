package main

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

/**
任务 1：区块链读写 任务目标
使用 Sepolia 测试网络实现基础的区块链交互，包括查询区块和发送交易。
 具体任务
环境搭建
安装必要的开发工具，如 Go 语言环境、 go-ethereum 库。
注册 Infura 账户，获取 Sepolia 测试网络的 API Key。
查询区块
编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
实现查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
输出查询结果到控制台。
发送交易
准备一个 Sepolia 测试网络的以太坊账户，并获取其私钥。
编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
构造一笔简单的以太币转账交易，指定发送方、接收方和转账金额。
对交易进行签名，并将签名后的交易发送到网络。
输出交易的哈希值。
*/

func main1() {
	client, err := ethclient.Dial("")
	if err != nil {
		log.Fatal(err)
	}

	//1.查询区块
	blockNumber := big.NewInt(5671744)

	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Block Hash:", block.Hash().Hex())
	fmt.Println("Block Number:", block.Number().String())
	fmt.Println("Block Time:", block.Time())
	fmt.Println("Transaction Count:", len(block.Transactions()))

	//2.发送交易
	privateKeyString := "YOUR_PRIVATE_KEY" //替换为你的私钥
	privateKey, err := crypto.HexToECDSA(privateKeyString)
	if err != nil {
		log.Fatal(err)
	}

	fromAddress := common.HexToAddress("0x82507643C62CbeC58DA0C67ea2de3Ead3A8bfe18")
	toAddress := common.HexToAddress("0x6DfD2f496A6Ba0458789Dd75Bda35b9BE9f2EAF1")

	//构造交易
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	value := big.NewInt(100000000000000000) // 0.1 ETH
	gasLimit := uint64(21000)               // gas limit
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	//签名交易
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal(err)
	}

	//发送交易
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Transaction Hash:", signedTx.Hash().Hex()) //真实交易hash 0xbda832bb740c809de0b9135c3b4b9d0e349b640216844bee33285320840e2bf5
}
