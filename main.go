package main

import (
	"context"
	"fmt"
	"log"

	"dapp/counter"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

/**
任务 2：合约代码生成 任务目标
使用 abigen 工具自动生成 Go 绑定代码，用于与 Sepolia 测试网络上的智能合约进行交互。
 具体任务
编写智能合约
使用 Solidity 编写一个简单的智能合约，例如一个计数器合约。
编译智能合约，生成 ABI 和字节码文件。
使用 abigen 生成 Go 绑定代码
安装 abigen 工具。
使用 abigen 工具根据 ABI 和字节码文件生成 Go 绑定代码。
使用生成的 Go 绑定代码与合约交互
编写 Go 代码，使用生成的 Go 绑定代码连接到 Sepolia 测试网络上的智能合约。
调用合约的方法，例如增加计数器的值。
输出调用结果。
*/

func main() {
	// client, err := ethclient.Dial("url")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// privateKeyString := "private_key" //替换为你的私钥
	// privateKey, err := crypto.HexToECDSA(privateKeyString)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fromAddress := common.HexToAddress("0x82507643C62CbeC58DA0C67ea2de3Ead3A8bfe18")

	// //构造交易
	// nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// gasLimit := uint64(3000000) // gas limit
	// gasPrice, err := client.SuggestGasPrice(context.Background())
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// chainID, err := client.NetworkID(context.Background())
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// auth.Nonce = big.NewInt(int64(nonce))
	// auth.Value = big.NewInt(0) // in wei
	// auth.GasLimit = gasLimit   // in units
	// auth.GasPrice = gasPrice

	// address, tx, instance, err := counter.DeployCounter(auth, client)//合约地址 0x08ee331C50279C14CBb730233E1708339e6992Ca
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println(address.Hex())
	// fmt.Println(tx.Hash().Hex())

	// instance.Increment(&bind.TransactOpts{})

	// count, err := instance.GetCount(&bind.CallOpts{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("Current Count:", count)

	client, err := ethclient.Dial("url")
	if err != nil {
		log.Fatal(err)
	}

	privateKeyString := "private_key" //替换为你的私钥
	privateKey, err := crypto.HexToECDSA(privateKeyString)
	if err != nil {
		log.Fatal(err)
	}

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	opt, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	counterContract, err := counter.NewCounter(common.HexToAddress("0x08ee331C50279C14CBb730233E1708339e6992Ca"), client)
	if err != nil {
		log.Fatal(err)
	}

	// tx, err := counterContract.Increment(opt)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("tx hash:", tx.Hash().Hex())
	// counterValue, err := counterContract.GetCount(&bind.CallOpts{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("counterValue:", counterValue)

	tx1, err := counterContract.Increment(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx1 hash:", tx1.Hash().Hex())
	counterValue1, err := counterContract.GetCount(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("counterValue1:", counterValue1)

}
