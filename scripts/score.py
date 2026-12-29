"""Original night music and foley. Regenerate with python3 scripts/score.py."""
from math import sin, tau, exp, tanh
from random import Random
from pathlib import Path
from array import array
import sys
import wave

rate=22050
rng=Random(247)
output=Path(__file__).resolve().parent.parent/'client'/'audio'
output.mkdir(exist_ok=True)

def save(name,track):
    norm=.76/max(abs(x) for x in track)
    data=array('h',(int(32764*tanh(x*norm)) for x in track))
    if sys.byteorder!='little':
        data.byteswap()
    with wave.open(str(output/(name+'.wav')),'wb') as f:
        f.setparams((1,2,rate,0,'NONE','not compressed'))
        f.writeframes(data.tobytes())

def layer(buf,start,note,length,gain,harmonics,decay=3,attack=.005):
    f=440*2**((note-69)/12)
    k=int(rate*start)
    for ratio,val,life in harmonics:
        phi=rng.random()*tau
        step=f*tau*ratio/rate
        count=int(rate*length)
        decay_factor=exp(-decay*life/count)
        level=val*gain
        for i in range(count):
            env=min(1,i/(rate*attack),(count-i)/(rate*.12))
            buf[(k+i)%len(buf)]+=level*env*sin(phi)
            phi+=step
            level*=decay_factor

wood=[(1,1,1),(2.001,.39,1.36),(3.005,.16,2.25),(4.002,.055,2.7)]
bronze=[(.5,.43,.87),(1,1,.84),(1.191,.19,1.25),(1.503,.18,1.55),(2.004,.40,1.06),(2.706,.16,2.5),(3.39,.07,3.0),(4.11,.18,3.6)]
strings=[(1,.71,1),(1.005,.59,1.15),(2.001,.16,1.24),(3.01,.07,2)]
water=[0.]*(32*rate)
bass=treble=0.
for i in range(len(water)):
    t=i/rate
    x=rng.uniform(-1,1)
    bass=.976*bass+.024*x
    treble=.68*treble+.32*x
    swell=.91+.17*sin(t*tau/8)+.08*sin(t*tau*7/32)
    water[i]=swell*(bass+.105*treble)*min(1,i/380,(len(water)-i)/380)
for _ in range(375):
    k=rng.randrange(len(water))
    f=tau*rng.uniform(450,3200)/rate
    amplitude=rng.random()**4*.09
    for q in range(1600):
        water[(k+q)%len(water)]+=amplitude*sin(f*q*(1+.0003*q))*min(q/45,1)*exp(-q/200)
save("wash",water)
air=[0.]*(48*rate)
for j,bass in enumerate([38,34,41,36,38,34,31,33]):
    layer(air,6*j,bass,9,.20,strings,1.8,1.7)
    layer(air,6*j+.96,bass+7,7,.12,strings,1.9,1.75)
for j,line in enumerate([[62,69,76,77,76,69],[58,65,69,72,69],[60,65,69,67,64],[60,64,67,74],[62,69,76,81,79],[58,65,69,77,76,72],[55,62,65,69,67],[57,64,69,76,74,69]]):
    for idx,n in enumerate(line):
        at=6*j+[0,.775,1.58,2.3,3.83,4.6][idx]+rng.uniform(-.029,.029)
        layer(air,at,n,4.5,.21 if idx==0 else .125,wood,5,.011)
        layer(air,at+.423,n,3.8,.028,wood,5,.04)
for at,n in [(2.3,77),(14.36,69),(20.3,74),(26.3,81),(32.35,77),(43.55,69)]:
    layer(air,at,n,8,.09,bronze,5)
save("crossing",air)
pulse=[0.]*(12*rate)
for i in range(16):
    layer(pulse,i*.75,38 if i%4 else 31,.7,.45 if i%2==0 else .18,wood,6,.015)
    layer(pulse,i*.75+.49,50+i%2,.4,.11,wood,4,.007)
save("pulse",pulse)
for name,n,duration,parts in [('knock',60,.24,wood),('strike',62,7,bronze)]:
    buf=[0.]*int(rate*duration)
    layer(buf,0,n,duration,.45,parts,6)
    save(name,buf)
