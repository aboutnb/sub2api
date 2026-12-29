// Isolated EVM only. Supply Kedaya contracts/evm-forwarder/src as argv[2].
const { readFileSync } = require('node:fs')
const { join } = require('node:path')
const assert = require('node:assert/strict')
const ganache = require('ganache')
const solc = require('solc')
const { BrowserProvider, ContractFactory, Contract, getCreate2Address } = require('ethers')

const sources = {}
for (const name of ['KedayaDepositHub', 'KedayaDepositHubProxy', 'KedayaDepositHubV2', 'KedayaDepositReceiverV2']) {
  const file = name + '.sol'
  sources[file] = { content: readFileSync(join(process.argv[2], file), 'utf8') }
}
sources['Token.sol'] = { content: `pragma solidity ^0.8.20;
contract Token {
  mapping(address => uint) public balanceOf;
  function mint(address to, uint n) external {balanceOf[to]+=n;}
  function transfer(address to, uint n) external returns(bool) {
    balanceOf[msg.sender]-=n; balanceOf[to]+=n; return true;
  }
}` }
const result = JSON.parse(solc.compile(JSON.stringify({
  language: 'Solidity', sources, settings: {
    viaIR: true, optimizer: { enabled: true, runs: 200 }, evmVersion: 'shanghai',
    outputSelection: { '*': { '*': ['abi','evm.bytecode.object'] } }
  }
})))
for (const issue of result.errors || []) if (issue.severity === 'error') throw Error(issue.formattedMessage)
const rpc = ganache.provider({ chain: { chainId: 31337, hardfork: 'shanghai' }, logging: { quiet: true } })
async function verify() {
  const provider = new BrowserProvider(rpc, undefined, { cacheTimeout: -1, pollingInterval: 30 })
  const [owner, operator, user, a, b, c] = await Promise.all(Array.from({ length: 6 }, (_, i) => provider.getSigner(i)))
  const submit = async promise => assert.equal((await (await promise).wait()).status, 1)
  async function deploy(name, ...args) {
    const art = result.contracts[name + '.sol'][name]
    const contract = await new ContractFactory(art.abi, art.evm.bytecode.object, owner).deploy(...args)
    return contract.waitForDeployment()
  }
  const token = await deploy('Token')
  const old = await deploy('KedayaDepositHub', a.address, owner.address)
  const impl = await deploy('KedayaDepositHubV2')
  const init = impl.interface.encodeFunctionData('initialize', [b.address, owner.address, 3600])
  const proxy = await deploy('KedayaDepositHubProxy', impl.target, init)
  const hub = new Contract(proxy.target, impl.interface, owner)
  const salt = await old.computeSalt(17)
  assert.equal(salt, await hub.computeSalt(17))
  for (const contract of [old, hub]) {
    await submit(contract.setOperator(operator.address, true))
    await submit(contract.setTokenAllowed(token.target, true))
    assert.equal(await contract.predictDepositAddress(salt), getCreate2Address(contract.target, salt, await contract.initCodeHash()))
    await assert.rejects(contract.connect(operator).setOperator.staticCall(user.address, true))
  }
  const first = await old.predictDepositAddress(salt)
  const second = await hub.predictDepositAddress(salt)
  const undeployed = await hub.predictDepositAddress(await hub.computeSalt(18))
  assert.notEqual(first, second)
  async function pay(contract, address, recipient, amount) {
    const before = await token.balanceOf(recipient)
    await submit(token.mint(address, amount))
    await assert.rejects(contract.connect(user).sweepERC20.staticCall(salt, token.target))
    await submit(contract.connect(operator).sweepERC20(salt, token.target, {gasLimit:1500000}))
    assert.equal(await token.balanceOf(address), 0n)
    assert.equal(await token.balanceOf(recipient), before + amount)
    try { await submit(contract.connect(operator).sweepERC20(salt, token.target)) } catch (e) {
      if (e.code !== 'CALL_EXCEPTION') throw e
    }
    assert.equal(await token.balanceOf(recipient), before + amount)
  }
  await pay(old, first, a.address, 11n)
  await pay(hub, second, b.address, 13n)
  await assert.rejects(hub.connect(operator).scheduleTreasuryChange.staticCall(c.address))
  await submit(hub.scheduleTreasuryChange(c.address))
  await assert.rejects(hub.executeTreasuryChange.staticCall())
  assert.equal(await hub.treasury(), b.address)
  await rpc.request({method:'evm_increaseTime', params:[3601]})
  await rpc.request({method:'evm_mine', params:[]})
  await submit(hub.executeTreasuryChange({gasLimit:300000}))
  assert.equal(await hub.treasury(), c.address)
  assert.equal(await hub.predictDepositAddress(salt), second)
  assert.equal(await hub.predictDepositAddress(await hub.computeSalt(18)), undeployed)
  await pay(old, first, a.address, 19n)
  await pay(hub, second, c.address, 23n)
  assert.deepEqual(await Promise.all([a,b,c].map(x => token.balanceOf(x.address))), [30n,13n,23n])
  const before = await provider.getBalance(c.address)
  await submit(user.sendTransaction({ to: second, value: 100000n }))
  await submit(hub.connect(operator).sweepNative(salt))
  assert.equal(await provider.getBalance(c.address), before + 100000n)
  console.log('local EVM: v1 A=30, v2 B=13 C=23; timelock, replay, continued receipt, native and role checks passed')
}
verify().catch(e => {console.error(e.shortMessage || e.message); process.exitCode=1}).finally(() => rpc.disconnect())
