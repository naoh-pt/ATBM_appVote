import assert from 'node:assert/strict';
import { createHash, randomBytes } from 'node:crypto';
import { createServer, request } from 'node:http';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';

const requireProbe = createRequire(resolve(process.env.POC_RUNTIME ?? '.poc-runtime', 'package.json'));
const { Client } = requireProbe('pg');
const config = { host: '127.0.0.1', port: 55439, user: 'vote_test', statement_timeout: 5000 };
const admin = new Client({ ...config, database: 'postgres' });
const suffix = randomBytes(4).toString('hex');
const issuerDb = 'issuer_' + suffix;
const boxDb = 'box_' + suffix;
const issuerRole = 'issue_role_' + suffix;
const boxRole = 'box_role_' + suffix;
const connections = [];

async function connect(database, user = config.user) {
    const connection = new Client({ ...config, database, user });
    await connection.connect();
    connections.push(connection);
    return connection;
}

async function transaction(connection, operation) {
    await connection.query('BEGIN');
    try {
        const result = await operation();
        await connection.query('COMMIT');
        return result;
    } catch (error) {
        await connection.query('ROLLBACK');
        throw error;
    }
}

// Database/inbound-header probe. Tickets and issuance responses are synthetic fixtures.
async function issue(connection, account, blinded) {
    return transaction(connection, async () => {
        const eligibility = await connection.query(
            'SELECT allowed FROM eligible WHERE account=$1 AND election=1 FOR UPDATE', [account]);
        if (!eligibility.rows[0]?.allowed) return { status: 403 };
        const previous = await connection.query(
            'SELECT blind, reply FROM issued WHERE account=$1 AND election=1', [account]);
        if (previous.rowCount) {
            const row = previous.rows[0];
            return row.blind === blinded ? { status: 200, reply: row.reply } : { status: 409 };
        }
        const reply = randomBytes(24).toString('hex');
        await connection.query('INSERT INTO issued VALUES (1,$1,$2,$3)', [account, blinded, reply]);
        return { status: 201, reply };
    });
}

async function receiveLocked(connection, serial, packageDigest) {
    await connection.query('SELECT id FROM election WHERE id=1 FOR UPDATE');
    const previous = await connection.query('SELECT digest, receipt FROM ballot WHERE election=1 AND serial=$1', [serial]);
    if (previous.rowCount) {
        const row = previous.rows[0];
        return row.digest === packageDigest ? { status: 200, receipt: row.receipt } : { status: 409 };
    }
    const { rows } = await connection.query(
        'SELECT state=$1 AND clock_timestamp() < ends AS open FROM election WHERE id=1', ['OPEN']);
    if (!rows[0].open) return { status: 410 };
    const receipt = randomBytes(24).toString('hex');
    await connection.query('INSERT INTO ballot VALUES (1,$1,$2,$3)', [serial, packageDigest, receipt]);
    return { status: 201, receipt };
}

async function awaitBlocked(connection, blockedPid) {
    for (let attempt = 0; attempt < 50; attempt++) {
        const result = await connection.query(
            'SELECT $1 = ANY(pg_blocking_pids($2)) AS blocked', [connection.processID, blockedPid]);
        if (result.rows[0].blocked) return;
        await delay(20);
    }
    assert.fail('Expected second PostgreSQL connection to block on the election row');
}

async function closeElection(connection) {
    return transaction(connection, async () => {
        await connection.query('SELECT id FROM election WHERE id=1 FOR UPDATE');
        const { rows } = await connection.query(
            'SELECT clock_timestamp() >= ends AS due FROM election WHERE id=1');
        if (!rows[0].due) return { status: 409 };
        await connection.query("UPDATE election SET state='CLOSED' WHERE id=1");
        const { rows: snapshot } = await connection.query('SELECT count(*) FROM ballot');
        return { status: 200, count: snapshot[0].count };
    });
}

const audit = [];
let server;
try {
    await admin.connect();
    console.log('PostgreSQL: ' + (await admin.query('SHOW server_version')).rows[0].server_version);
    for (const [database, role] of [[issuerDb, issuerRole], [boxDb, boxRole]]) {
        await admin.query('CREATE ROLE ' + role + ' LOGIN');
        await admin.query('CREATE DATABASE ' + database);
        await admin.query('REVOKE CONNECT ON DATABASE ' + database + ' FROM PUBLIC');
        await admin.query('GRANT CONNECT ON DATABASE ' + database + ' TO ' + role);
    }
    const issuerAdmin = await connect(issuerDb);
    const boxAdmin = await connect(boxDb);
    await issuerAdmin.query(
        'CREATE TABLE eligible (election int, account text, allowed bool NOT NULL, PRIMARY KEY(election,account))');
    await issuerAdmin.query(
        'CREATE TABLE issued (election int, account text, blind text NOT NULL, reply text NOT NULL, PRIMARY KEY(election,account))');
    await issuerAdmin.query("INSERT INTO eligible VALUES (1,'Lan',true),(1,'Binh',false)");
    await issuerAdmin.query('GRANT SELECT, UPDATE ON eligible TO ' + issuerRole);
    await issuerAdmin.query('GRANT SELECT, INSERT ON issued TO ' + issuerRole);
    await boxAdmin.query('CREATE TABLE election (id int PRIMARY KEY, state text NOT NULL, ends timestamptz NOT NULL)');
    await boxAdmin.query(
        'CREATE TABLE ballot (election int REFERENCES election, serial text, digest text NOT NULL, receipt text UNIQUE NOT NULL, PRIMARY KEY(election,serial))');
    await boxAdmin.query("INSERT INTO election VALUES (1,'OPEN',clock_timestamp() + interval '5 minute')");
    await boxAdmin.query('GRANT SELECT, UPDATE ON election TO ' + boxRole);
    await boxAdmin.query('GRANT SELECT, INSERT ON ballot TO ' + boxRole);
    const issueA = await connect(issuerDb, issuerRole);
    const issueB = await connect(issuerDb, issuerRole);
    const boxA = await connect(boxDb, boxRole);
    const boxB = await connect(boxDb, boxRole);
    await assert.rejects(connect(boxDb, issuerRole), { code: '42501' });
    await assert.rejects(connect(issuerDb, boxRole), { code: '42501' });
    const issued = await Promise.all([issue(issueA, 'Lan', 'blind-A'), issue(issueB, 'Lan', 'blind-B')]);
    assert.deepEqual(issued.map((result) => result.status).sort(), [201, 409]);
    const winner = issued.findIndex((result) => result.status === 201);
    assert.deepEqual(await issue(issueB, 'Lan', ['blind-A', 'blind-B'][winner]),
        { status: 200, reply: issued[winner].reply });
    assert.equal((await issue(issueB, 'Binh', 'blind-C')).status, 403);
    assert.equal((await issuerAdmin.query('SELECT count(*) FROM issued')).rows[0].count, '1');
    console.log('P4-ISSUE PASS: 1 row, concurrent 201/409, same reply on retry, ineligible 403, crossed DB roles denied');

    const rollback = new Error('simulated failure before commit');
    await assert.rejects(transaction(boxA, async () => {
        assert.equal((await receiveLocked(boxA, 'rollback-serial', 'rollback-digest')).status, 201);
        throw rollback;
    }), { message: rollback.message });
    assert.equal((await boxAdmin.query('SELECT count(*) FROM ballot')).rows[0].count, '0');

    const ticket = Buffer.from('synthetic anonymous package');
    const digest = createHash('sha256').update(ticket).digest('hex');
    let loseFirstResponse = true;
    let httpError;
    server = createServer(async (req, res) => {
        try {
            const metadata = ['authorization', 'cookie', 'traceparent', 'x-device-id'];
            if (metadata.some((key) => key in req.headers)) {
                audit.push({ status: 400 });
                res.writeHead(400).end();
                return;
            }
            const chunks = [];
            for await (const chunk of req) chunks.push(chunk);
            assert.deepEqual(Buffer.concat(chunks), ticket);
            const result = await transaction(boxA, () => receiveLocked(boxA, 'ticket-1', digest));
            audit.push({ status: result.status });
            if (loseFirstResponse) {
                loseFirstResponse = false;
                res.destroy();
                return;
            }
            res.writeHead(result.status).end(result.receipt);
        } catch (error) {
            httpError = error;
            res.writeHead(500).end();
        }
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    function post(headers = {}) {
        return new Promise((resolve, reject) => {
            const req = request({
                hostname: '127.0.0.1', port: server.address().port, method: 'POST', path: '/ballots',
                headers: { 'content-length': ticket.length, ...headers },
            }, (res) => {
                res.setEncoding('utf8');
                let body = '';
                res.on('data', (chunk) => { body += chunk; });
                res.on('end', () => resolve({ status: res.statusCode, receipt: body }));
            });
            req.on('error', reject);
            req.end(ticket);
        });
    }
    await assert.rejects(post(), { code: 'ECONNRESET' });
    const committed = (await boxAdmin.query("SELECT receipt FROM ballot WHERE serial='ticket-1'")).rows[0];
    assert(committed);
    const retry = await post();
    assert.deepEqual(retry, { status: 200, receipt: committed.receipt });
    assert.equal((await post({ authorization: 'Bearer IDENTITY_FIXTURE' })).status, 400);
    assert.equal((await post({ cookie: 'IDENTITY_FIXTURE' })).status, 400);
    assert.equal((await post({ traceparent: 'IDENTITY_FIXTURE' })).status, 400);
    assert.equal((await post({ 'x-device-id': 'IDENTITY_FIXTURE' })).status, 400);
    assert.equal(httpError, undefined);
    assert.deepEqual(audit, [{ status: 201 }, { status: 200 }, ...Array.from({ length: 4 }, () => ({ status: 400 }))]);
    const concurrent = await Promise.all([boxA, boxB].map(
        (connection) => transaction(connection, () => receiveLocked(connection, 'ticket-2', 'same'))));
    assert.deepEqual(concurrent.map((result) => result.status).sort(), [200, 201]);
    assert.equal(concurrent[0].receipt, concurrent[1].receipt);
    assert.equal((await transaction(boxB, () => receiveLocked(boxB, 'ticket-2', 'different'))).status, 409);
    assert.equal((await boxAdmin.query('SELECT count(*) FROM ballot')).rows[0].count, '2');
    console.log('P4-BALLOT PASS: rollback, two-connection dedup, conflict 409, real HTTP disconnect after commit and same receipt');

    assert.deepEqual(await closeElection(boxB), { status: 409 });
    await boxAdmin.query("UPDATE election SET ends=clock_timestamp() + interval '2 seconds' WHERE id=1");
    await boxA.query('BEGIN');
    const last = await receiveLocked(boxA, 'last', 'last-digest');
    assert.equal(last.status, 201);
    const closing = closeElection(boxB);
    try {
        await awaitBlocked(boxA, boxB.processID);
        await boxAdmin.query('SELECT pg_sleep_until(ends) FROM election WHERE id=1');
    } finally {
        await boxA.query('COMMIT');
    }
    assert.deepEqual(await closing, { status: 200, count: '3' });
    assert.equal((await transaction(boxA, () => receiveLocked(boxA, 'after-close', 'new'))).status, 410);
    assert.deepEqual(await transaction(boxA, () => receiveLocked(boxA, 'last', 'last-digest')),
        { status: 200, receipt: last.receipt });
    console.log('P4-CLOSE PASS: PostgreSQL reports close blocked by last cast, 3 rows in snapshot, new cast 410, old receipt returned');
    console.log('P4-HEADERS PASS: test receiver rejects 4 identity headers; temporary audit only records response codes');
} finally {
    if (server) await new Promise((resolve) => server.close(resolve));
    for (const connection of connections.reverse()) await connection.end();
    try {
        for (const database of [issuerDb, boxDb]) await admin.query('DROP DATABASE IF EXISTS ' + database);
        for (const role of [issuerRole, boxRole]) await admin.query('DROP ROLE IF EXISTS ' + role);
    } finally {
        await admin.end();
    }
}
