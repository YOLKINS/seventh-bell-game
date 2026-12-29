shader_type canvas_item;
uniform sampler2D atlas:source_color,filter_nearest;
uniform float strip = 0.;
uniform float horizon = .31;
uniform float current = 1.;
uniform float dawn = 0.;
uniform float quiet = 0.;
uniform vec2 pixels;
uniform vec3 attitude = vec3(1.);
uniform vec2 glints[8];
uniform int lamp_count;
float noise(vec2 p) {
	vec3 q = fract(p.xyx * .1031);
	q += dot(q, q.yzx + 33.33);
	return fract((q.x + q.y) * q.z);
}
vec3 skyline(vec2 p) {
	return texture(atlas,vec2(clamp(p.x,.0,.999),(strip+clamp(p.y,.0,1.)*.965+.015)/3.)).rgb;
}
void fragment(){
	vec2 p = floor(UV * pixels) / pixels;
	float d = (p.y-horizon*.85)/(1.-horizon*.85);
	vec3 base = skyline(vec2(p.x,p.y/horizon));
	if(d>0.) {
		float t = TIME*.8;
		float y = p.y*pixels.y;
		float x = p.x*pixels.x;
		float wave = sin(y*.7+t*current+x*.028)+sin(y*.31-t*2.+x*.06);
		float row = noise(vec2(floor(y),1.));
		vec2 flow = vec2(x*.05+wave*.3 + t*.5*current, y-wave*.14);
		float sparkle = noise(floor(flow*vec2(1.9,.8))) * noise(floor(flow*vec2(1.1,1.)));
		float sway = (row-.5)*.055 + (wave-.5)*.012;
		vec3 reflection = skyline(vec2(p.x+sway*(.4+d),.83-d*.71+.035*wave));
		float glow = abs(p.x-.58+sway*2.);
		vec3 water = mix(vec3(.019,.095,.135),vec3(.038,.31,.34),clamp(.45+wave*.077+sparkle*.2+d*.4-glow,.0,1.));
		water += vec3(.043,.21,.21)*smoothstep(.14,.0,glow)*(.35+sparkle+.09*wave);
		water += reflection*(.2+sparkle*.72)*(.9-d*.72);
		if(sparkle > .74-.38*smoothstep(.13,.0,glow)) water+=vec3(.25,.58,.47)*sparkle*(.65+wave*.18);
		for(int k=0;k<lamp_count;k++){
			vec2 v=p-glints[k];
			if(v.y>0. && v.y<.29){
				float spec=clamp(1.-abs(v.x+sway*(.18+v.y)*2.)*30.,0.,1.);
				water+=vec3(1.,.49,.066)*spec*(.23+2.4*sparkle)*max(1.-v.y/.29,0.);
			}
		}
		base=mix(base,water,smoothstep(0.,.15,d));
	}
	base *= vec3(1.+.37*dawn,1.+.19*dawn,1.+.07*dawn);
	base += vec3(.35,.19,.03)*dawn*max(.0,1.-p.y*1.3);
	base *= 1.-(length((p-.5)*vec2(1.,1.15))-.18)*(.47+quiet*.5);
	COLOR=vec4(base*attitude,1.);
}
