# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Keeps tests/golden/pages-<list>.tsv.gz small: what repeats from row to row
# is stored once, in pages-<list>.values.tsv.gz, by its SHA-256. In a row's
# facts, a value whose JSON is longer than 512 bytes (in the maps of the
# page's and the posts' facts, each of their values) becomes {"$ref":"<hash>"};
# a page is a JSON list of its lines, each longer than 64 bytes a
# {"$ref":"<hash>"} of its own. hes/fake_test.go puts them back.
#   python3 -I compact.py expand <golden.tsv.gz> > rows.tsv
#   python3 -I compact.py compact <rows.tsv> <golden.tsv.gz>
import gzip, hashlib, json, os, sys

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
    return golden[:-len('.tsv.gz')] + '.values.tsv.gz'

def load_values(golden):
    table = {}
    path = values_path(golden)
    if os.path.exists(path):
        with gzip.open(path, 'rt', encoding='utf-8', errors='surrogateescape', newline='\n') as f:
            for line in f:
                h, v = line.rstrip('\n').split('\t', 1)
                table[h] = unesc(v)
    return table

def put(table, text):
    h = hashlib.sha256(text.encode('utf-8', 'surrogateescape')).hexdigest()[:20]
    table[h] = text
    return {'$ref': h}

# The maps of facts and of posts are opened; any other value that is long
# is stored once.
OPEN = ('page', 'posts', 'others', 'facts')

def shrink(v, table, key=None, parent=None, depth=0):
    if isinstance(v, (dict, list)) and (depth == 0 or key in OPEN or (depth == 2 and parent in ('posts', 'others'))):
        if isinstance(v, dict):
            return {k: shrink(x, table, k, key, depth + 1) for k, x in v.items()}
        return [shrink(x, table, i, key, depth + 1) for i, x in enumerate(v)]
    if len(dumps(v)) > 512:
        return put(table, dumps(v))
    return v

def grow(v, table):
    if isinstance(v, dict):
        if list(v) == ['$ref']:
            return json.loads(table[v['$ref']])
        return {k: grow(x, table) for k, x in v.items()}
    if isinstance(v, list):
        return [grow(x, table) for x in v]
    return v

def main():
    mode = sys.argv[1]
    if mode == 'expand':
        golden = sys.argv[2]
        if not os.path.exists(golden):
            return
        table = load_values(golden)
        with gzip.open(golden, 'rt', encoding='utf-8', errors='surrogateescape', newline='\n') as f:
            for line in f:
                c = line.rstrip('\n').split('\t')
                facts = dumps(grow(json.loads(unesc(c[3])), table))
                page = unesc(c[4])
                if page.startswith('['):
                    page = ''.join(table[x['$ref']] if isinstance(x, dict) else x for x in json.loads(page))
                row = [unesc(x) for x in c[:3]] + [facts, page]
                sys.stdout.buffer.write(('\t'.join(esc(x) for x in row) + '\n').encode('utf-8', 'surrogateescape'))
        return
    rows, golden = sys.argv[2], sys.argv[3]
    table = {}
    out = []
    with open(rows, encoding='utf-8', errors='surrogateescape', newline='\n') as f:
        for line in f:
            c = [unesc(x) for x in line.rstrip('\n').split('\t')]
            facts = dumps(shrink(json.loads(c[3]), table))
            page = c[4]
            if not page.startswith('sha256:'):
                parts = []
                for l in page.splitlines(keepends=True):
                    parts.append(put(table, l) if len(l) > 64 else l)
                page = dumps(parts)
            out.append('\t'.join(esc(x) for x in c[:3] + [facts, page]) + '\n')
    with gzip.GzipFile(golden, 'wb', 9, mtime=0) as z:
        z.write(''.join(out).encode('utf-8', 'surrogateescape'))
    with gzip.GzipFile(values_path(golden), 'wb', 9, mtime=0) as z:
        for h in sorted(table):
            z.write((h + '\t' + esc(table[h]) + '\n').encode('utf-8', 'surrogateescape'))

main()
