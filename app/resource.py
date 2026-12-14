"""Rebuild amd64 Windows resources from the included owned icon and manifest."""
from pathlib import Path
import struct as st
root=Path(__file__).parent
raw=(root/'AURUM.ico').read_bytes()
reserved,kind,count=st.unpack_from('<HHH',raw)
assert reserved==0 and kind==1
icons=[]
for i in range(count):
    w,h,colors,_,planes,bits,n,offset=st.unpack_from('<BBBBHHII',raw,6+i*16)
    icons.append((w,h,colors,planes,bits,raw[offset:offset+n]))
group=st.pack('<HHH',0,1,count)+b''.join(st.pack('<BBBBHHIH',w,h,colors,0,planes,bits,len(data),i+3) for i,(w,h,colors,planes,bits,data) in enumerate(icons))
tree={3:{i+3:{1033:data} for i,(*_,data) in enumerate(icons)},14:{2:{1033:group}},24:{1:{1033:(root/'AURUM.manifest').read_bytes()}}}
resource=bytearray();leaves=[]
def alloc(n):
    off=len(resource);resource.extend(b'\0'*n);return off
def directory(node):
    off=alloc(16+8*len(node));st.pack_into('<IIHHHH',resource,off,0,0,0,0,0,len(node))
    for i,(key,value) in enumerate(sorted(node.items())):
        if isinstance(value,dict):target=directory(value)|0x80000000
        else:target=alloc(16);leaves.append((target,value))
        st.pack_into('<II',resource,off+16+8*i,key,target)
    return off
assert directory(tree)==0
for off,data in leaves:
    alloc((-len(resource))%4);where=alloc(len(data));resource[where:where+len(data)]=data;st.pack_into('<IIII',resource,off,where,len(data),0,0)
alloc((-len(resource))%4)
relocations=b''.join(st.pack('<IIH',off,0,3) for off,_ in leaves)
start=60;syms=start+len(resource)+len(relocations)
coff=st.pack('<HHIIIHH',0x8664,1,0,syms,1,0,0)
section=st.pack('<8sIIIIIIHHI',b'.rsrc\0\0\0',0,0,len(resource),start,start+len(resource),0,len(leaves),0,0x40000040)
symbol=st.pack('<8sIhHBB',b'.rsrc\0\0\0',0,1,0,3,0)
(root/'resource_windows_amd64.syso').write_bytes(coff+section+resource+relocations+symbol+st.pack('<I',4))
print('Embedded AURUM icon and non-elevating DPI-aware manifest.')
