package goja

import "testing"

func TestAsyncGeneratorReturn(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; yield 2; }
	var it = gen();
	var r1 = await it.next();
	var r2 = await it.return(9);
	var r3 = await it.next();
	return r1.value + ":" + r2.value + ":" + r2.done + ":" + r3.done;
	`
	testAsyncFunc(SCRIPT, asciiString("1:9:true:true"), t)
}

func TestAsyncGeneratorThrow(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		try {
			yield 1;
		} catch (e) {
			yield "caught:" + e;
		}
	}
	var it = gen();
	var r1 = await it.next();
	var r2 = await it.throw("x");
	return r1.value + ":" + r2.value + ":" + r2.done;
	`
	testAsyncFunc(SCRIPT, asciiString("1:caught:x:false"), t)
}

func TestAsyncGeneratorFinallyReturn(t *testing.T) {
	const SCRIPT = `
	var log = [];
	async function* gen() {
		try { yield 1; } finally { log.push("fin"); }
	}
	var it = gen();
	await it.next();
	var r = await it.return(9);
	return r.value + ":" + r.done + ":" + log.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("9:true:fin"), t)
}

func TestAsyncGeneratorBodyThrows(t *testing.T) {
	const SCRIPT = `
	async function* gen() { throw new Error("boom"); }
	try {
		await gen().next();
		return "no";
	} catch (e) {
		return e.message;
	}
	`
	testAsyncFunc(SCRIPT, asciiString("boom"), t)
}

func TestAsyncGeneratorRejectedYieldOperand(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		try {
			yield Promise.reject(new Error("bad"));
		} catch (e) {
			yield "caught:" + e.message;
		}
	}
	var r = await gen().next();
	return r.value + ":" + r.done;
	`
	testAsyncFunc(SCRIPT, asciiString("caught:bad:false"), t)
}

func TestAsyncGeneratorAfterCompletion(t *testing.T) {
	const SCRIPT = `
	async function* gen() {}
	var it = gen();
	var a = await it.next();
	var b = await it.next();
	var c = await it.return(5);
	return a.done + ":" + b.done + ":" + c.done + ":" + c.value;
	`
	testAsyncFunc(SCRIPT, asciiString("true:true:true:5"), t)
}

func TestAsyncGeneratorNotConstructor(t *testing.T) {
	const SCRIPT = `
	async function* gen() {}
	try {
		new gen();
		return "constructed";
	} catch (e) {
		return e instanceof TypeError ? "typeerror" : "other";
	}
	`
	testAsyncFunc(SCRIPT, asciiString("typeerror"), t)
}

func TestAsyncGeneratorYieldStarAsync(t *testing.T) {
	const SCRIPT = `
	async function* inner() { yield 1; yield 2; return 3; }
	async function* outer() {
		var r = yield* inner();
		yield "r:" + r;
	}
	var it = outer();
	var a = await it.next();
	var b = await it.next();
	var c = await it.next();
	var d = await it.next();
	return a.value + ":" + b.value + ":" + c.value + ":" + d.done;
	`
	testAsyncFunc(SCRIPT, asciiString("1:2:r:3:true"), t)
}

func TestAsyncGeneratorYieldStarSync(t *testing.T) {
	const SCRIPT = `
	async function* g() { yield* [4, 5]; }
	var out = [];
	for await (const v of g()) out.push(v);
	return out.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("4,5"), t)
}

func TestAsyncGeneratorYieldStarThrow(t *testing.T) {
	const SCRIPT = `
	async function* inner() {
		try { yield 1; } catch (e) { yield "inner:" + e; }
	}
	async function* outer() { yield* inner(); yield "end"; }
	var it = outer();
	var a = await it.next();
	var b = await it.throw("x");
	var c = await it.next();
	return a.value + ":" + b.value + ":" + c.value;
	`
	testAsyncFunc(SCRIPT, asciiString("1:inner:x:end"), t)
}

func TestAsyncGeneratorYieldStarAwaitValues(t *testing.T) {
	const SCRIPT = `
	function* values() {
		yield Promise.resolve(10);
		yield Promise.resolve(20);
	}
	async function* g() { yield* values(); }
	var out = [];
	for await (const v of g()) out.push(v);
	return out.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("10,20"), t)
}
