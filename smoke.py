import urllib.request, urllib.error, json, concurrent.futures, sys, time
host=sys.argv[1].rstrip('/')
opener=urllib.request.build_opener(urllib.request.ProxyHandler({}) if host.startswith('http://127.0.0.1') else urllib.request.ProxyHandler())
def read(path,method='GET'):
 try: res=opener.open(urllib.request.Request(host+path,method=method),timeout=10)
 except urllib.error.HTTPError as e: res=e
 with res: return res.code,res.headers,res.read()
t0=time.monotonic()
s,h,b=read('/api/go/items/42'); assert s==200 and h.get('x-catalog-runtime')=='go-wasm' and json.loads(b)['id']=='42',(s,h,b)
cold=(time.monotonic()-t0)*1000
s,h,b=read('/old/items/42?a=b'); assert s==200 and h.get('x-catalog-proxy')=='go' and json.loads(b)['id']=='42',(s,h,b)
s,h,b=read('/api/go/items/42','HEAD'); assert s==200 and b==b''
s,h,b=read('/api/go/items/42','OPTIONS'); assert s==204 and h.get('Allow')=='GET, HEAD, OPTIONS' and b==b''
assert read('/api/go/items/42','POST')[0]==405
assert read('/api/go/items/no')[0]==404
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as ex:
 for t,(s,h,b) in enumerate(ex.map(read,[f'/api/go/items/{i}' for i in range(1,9)]),1): assert s==200 and json.loads(b)['id']==str(t)
print(f'PASS: direct GET, Go proxy rewrite, HEAD, OPTIONS, 405, 404, 8 requests (4 concurrent); first HTTP wall {cold:.1f} ms')
