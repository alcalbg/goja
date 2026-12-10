package goja

import "testing"

func TestAsyncGeneratorBasic(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		yield 1;
		yield 2;
		return 3;
	}
	var g = gen();
	var out = [];
	var r1 = await g.next();
	out.push(r1.value + ":" + r1.done);
	var r2 = await g.next();
	out.push(r2.value + ":" + r2.done);
	var r3 = await g.next();
	out.push(r3.value + ":" + r3.done);
	var r4 = await g.next();
	out.push(r4.value + ":" + r4.done);
	return out.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("1:false,2:false,3:true,undefined:true"), t)
}

func TestAsyncGeneratorForAwait(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; yield 2; yield 3; }
	var out = [];
	for await (const v of gen()) { out.push(v); }
	return out.join("");
	`
	testAsyncFunc(SCRIPT, asciiString("123"), t)
}

func TestAsyncGeneratorForAwaitInterleaving(t *testing.T) {
	const SCRIPT = `
	const actual = [];
	const iterations = 2;
	async function* naturalNumbers(start) {
		let current = start;
		while (current > 0) yield Promise.resolve(current--);
	}
	async function trigger() {
		for await (const num of naturalNumbers(iterations)) actual.push("Await: " + num);
	}
	function countdown(counter) {
		actual.push("Promise: " + counter);
		if (counter > 0) return Promise.resolve(counter - 1).then(countdown);
		return Promise.resolve();
	}
	const done = trigger();
	await countdown(iterations * 2);
	await done;
	return actual.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("Promise: 4,Promise: 3,Await: 2,Promise: 2,Promise: 1,Await: 1,Promise: 0"), t)
}

func TestAsyncGeneratorAwaitInside(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		var x = await Promise.resolve(5);
		yield x + 1;
	}
	var r = await gen().next();
	return r.value;
	`
	testAsyncFunc(SCRIPT, valueInt(6), t)
}

func TestAsyncGeneratorAwaitsYieldOperand(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield Promise.resolve(7); }
	var r = await gen().next();
	return r.value;
	`
	testAsyncFunc(SCRIPT, valueInt(7), t)
}

func TestAsyncGeneratorQueuedNext(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; yield 2; }
	var it = gen();
	var p1 = it.next();
	var p2 = it.next();
	var a = await p1;
	var b = await p2;
	return a.value + ":" + b.value;
	`
	testAsyncFunc(SCRIPT, asciiString("1:2"), t)
}

func TestAsyncGeneratorSymbolAsyncIterator(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; }
	var g = gen();
	return typeof g[Symbol.asyncIterator];
	`
	testAsyncFunc(SCRIPT, asciiString("function"), t)
}

func TestAsyncGeneratorFunctionConstructor(t *testing.T) {
	const SCRIPT = `
	var AGF = Object.getPrototypeOf(async function*() {}).constructor;
	var f = new AGF("a", "yield a;");
	var r = await f(4).next();
	return r.value;
	`
	testAsyncFunc(SCRIPT, valueInt(4), t)
}

func TestAsyncGeneratorMethodForms(t *testing.T) {
	const SCRIPT = `
	var obj = { async *m() { yield 1; } };
	class C { async *m() { yield 2; } }
	var a = await obj.m().next();
	var b = await new C().m().next();
	return a.value + ":" + b.value;
	`
	testAsyncFunc(SCRIPT, asciiString("1:2"), t)
}

func TestAsyncGeneratorToStringTag(t *testing.T) {
	const SCRIPT = `
	async function* gen() {}
	return Object.prototype.toString.call(gen());
	`
	testAsyncFunc(SCRIPT, asciiString("[object AsyncGenerator]"), t)
}
