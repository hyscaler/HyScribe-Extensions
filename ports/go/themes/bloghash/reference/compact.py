# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Keeps tests/golden/pages-<list>.tsv.bz2 small: what repeats from row to
# row is stored once, in pages-<list>.values.tsv.bz2, by its SHA-256, sorted
# by its text so that bzip2 finds what like values share. In a row's facts,
# a key of the page's, a post's or another post's facts longer than 128
# bytes becomes "$key:<hash>", and a value whose JSON is longer than 512
# bytes (in those maps, each of their values) becomes {"$ref":"<hash>"}; a
# page is a JSON list of its lines, each longer than 64 bytes a
# {"$ref":"<hash>"} of its own. bh/fake_test.go puts them back.
#   python3 -I compact.py expand <golden.tsv.bz2> > rows.tsv
#   python3 -I compact.py compact <rows.tsv> <golden.tsv.bz2>
# It also keeps reference/calls/keys.tsv.gz, the calls facts.php answers
# for each page: first, for each page and scope, fixture, variant, URL,
# scope and the numbers of its calls by commas; then each call once,
# "=<number>", kind, function and arguments, numbered in byte order. Rows
# as go test writes them in BH_MISSING are added with
#   python3 -I compact.py keys <keys.tsv.gz> [rows.tsv ...]
import bz2, gzip, hashlib, json, os, sys

def esc(s):
    return s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')

def unesc(s):
    out, i = [], 0
    while i < len(s):
        c = s[i]
        if c == '\\' and i + 1 < len(s):
            i += 1
            out.append({'n': '\n', 't': '\t', 'r': '\r', '\\': '\\'}[s[i]])
        else:
            out.append(c)
        i += 1
    return ''.join(out)

def dumps(v):
    return json.dumps(v, ensure_ascii=False, separators=(',', ':'))

def values_path(golden):
    return golden[:-len('.tsv.bz2')] + '.values.tsv.bz2'

def load_values(golden):
    table = {}
    path = values_path(golden)
    if os.path.exists(path):
        with bz2.open(path, 'rt', encoding='utf-8', errors='surrogateescape', newline='\n') as f:
            for line in f:
                h, v = line.rstrip('\n').split('\t', 1)
                table[h] = unesc(v)
    return table

def put(table, text):
    h = hashlib.sha256(text.encode('utf-8', 'surrogateescape')).hexdigest()[:20]
    table[h] = text
    return h

# The maps of facts and of posts are opened; any other value that is long
# is stored once.
OPEN = ('page', 'posts', 'others', 'facts')

def facts_map(key, parent, depth):
    return (depth == 1 and key == 'page') or (depth == 3 and key == 'facts') or (depth == 2 and parent == 'others')

def shrink(v, table, key=None, parent=None, depth=0):
    if isinstance(v, (dict, list)) and (depth == 0 or key in OPEN or (depth == 2 and parent in ('posts', 'others'))):
        if isinstance(v, dict):
            long_keys = facts_map(key, parent, depth)
            return {('$key:' + put(table, k) if long_keys and len(k.encode('utf-8', 'surrogateescape')) > 128 else k):
                    shrink(x, table, k, key, depth + 1) for k, x in v.items()}
        return [shrink(x, table, i, key, depth + 1) for i, x in enumerate(v)]
    if len(dumps(v)) > 512:
        return {'$ref': put(table, dumps(v))}
    return v

def grow(v, table):
    if isinstance(v, dict):
        if list(v) == ['$ref']:
            return json.loads(table[v['$ref']])
        return {(table[k[5:]] if k.startswith('$key:') else k): grow(x, table) for k, x in v.items()}
    if isinstance(v, list):
        return [grow(x, table) for x in v]
    return v

def expand(golden):
    if not os.path.exists(golden):
        return
    table = load_values(golden)
    with bz2.open(golden, 'rt', encoding='utf-8', errors='surrogateescape', newline='\n') as f:
        for line in f:
            c = line.rstrip('\n').split('\t')
            facts = dumps(grow(json.loads(unesc(c[3])), table))
            page = unesc(c[4])
            if page.startswith('['):
                page = ''.join(table[x['$ref']] if isinstance(x, dict) else x for x in json.loads(page))
            row = [unesc(x) for x in c[:3]] + [facts, page]
            sys.stdout.buffer.write(('\t'.join(esc(x) for x in row) + '\n').encode('utf-8', 'surrogateescape'))

def compact(rows, golden):
    table = {}
    out = []
    with open(rows, encoding='utf-8', errors='surrogateescape', newline='\n') as f:
        for line in f:
            c = [unesc(x) for x in line.rstrip('\n').split('\t')]
            facts = dumps(shrink(json.loads(c[3]), table))
            page = c[4]
            if not page.startswith('sha256:'):
                page = dumps([{'$ref': put(table, l)} if len(l) > 64 else l for l in page.splitlines(keepends=True)])
            out.append('\t'.join(esc(x) for x in c[:3] + [facts, page]) + '\n')
    with bz2.open(golden, 'wb', 9) as z:
        z.write(''.join(out).encode('utf-8', 'surrogateescape'))
    with bz2.open(values_path(golden), 'wb', 9) as z:
        for h in sorted(table, key=lambda h: (table[h], h)):
            z.write((h + '\t' + esc(table[h]) + '\n').encode('utf-8', 'surrogateescape'))

def keys(path, added):
    # Each page's scope and the set of its calls, a call being its kind,
    # function and arguments as bytes.
    scopes = {}
    if os.path.exists(path):
        calls = {}
        pages = []
        with gzip.open(path, 'rb') as f:
            for line in f:
                line = line.rstrip(b'\n')
                if line.startswith(b'='):
                    n, call = line[1:].split(b'\t', 1)
                    calls[n] = call
                elif line:
                    page, ids = line.rsplit(b'\t', 1)
                    pages.append((page, ids.split(b',')))
        for page, ids in pages:
            scopes.setdefault(page, set()).update(calls[n] for n in ids)
    for name in added:
        with open(name, 'rb') as f:
            for line in f:
                c = line.rstrip(b'\n').split(b'\t')
                if len(c) < 6:
                    continue
                scopes.setdefault(b'\t'.join(c[:4]), set()).add(b'\t'.join(c[4:]))
    number = {call: b'%d' % i for i, call in enumerate(sorted(set().union(*scopes.values())))}
    # No name and no time in the header, so the file is the same wherever it is written.
    with open(path, 'wb') as f, gzip.GzipFile('', 'wb', 9, f, mtime=0) as z:
        for page in sorted(scopes):
            z.write(page + b'\t' + b','.join(number[c] for c in sorted(scopes[page])) + b'\n')
        for call, n in sorted(number.items(), key=lambda x: int(x[1])):
            z.write(b'=' + n + b'\t' + call + b'\n')

def main():
    mode = sys.argv[1]
    if mode == 'expand':
        expand(sys.argv[2])
    elif mode == 'compact':
        compact(sys.argv[2], sys.argv[3])
    elif mode == 'keys':
        keys(sys.argv[2], sys.argv[3:])
    else:
        sys.exit('usage: compact.py expand|compact|keys ...')

main()
