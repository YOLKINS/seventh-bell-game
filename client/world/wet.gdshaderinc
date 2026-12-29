uniform vec3 lights[8];
uniform int light_count;
uniform vec3 attitude = vec3(1.);
uniform vec3 lower;
uniform vec2 bench;
uniform float fade = 1.0;
uniform float dawn = 0.0;
varying vec3 position;
varying float warm;
varying float shade;
float noise(vec2 p){
	vec3 q = fract(vec3(p.xyx)*vec3(.1151, .1031, .0973));
	q += dot(q, q.yzx+19.19);
	return fract((q.x+q.z)*q.y);
}
void vertex(){
	position = (MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
	warm = 0.;
	shade = 1.;
	if (bench.x > 0. && position.y < .1) {
		vec2 d = abs(position.xz-vec2(4.88,4.25))-bench;
		float edge = max(d.x,d.y);
		if (bench.x > 4.) {
			d = abs(position.xz-vec2(5.1,6.04))-vec2(1.12,.87);
			edge = min(edge,max(d.x,d.y));
			edge = min(edge,length(position.xz-vec2(6.47,7.56))-.68);
		}
		shade = mix(.58,1.,smoothstep(-.14,.3,edge));
	}
	for(int i = 0; i<light_count; i++){
		vec3 diff = position-lights[i];
		diff.y *= .65;
		warm += max(1.0/(.35+dot(diff,diff))-.045,0.);
	}
}
void fragment(){
	vec3 p = floor(position*50.)*.02;
	float grain = noise(p.xz*vec2(11.,53.)+p.y)+noise(p.xy*vec2(3.,17.)-p.z)-1.;
	vec3 tint = mix(vec3(.85,.94,1.05),vec3(1.14,1.09,.98),dawn);
	vec3 c = COLOR.rgb*tint*(1.+grain*.22);
	c += vec3(.41,.17,.031)*warm*(.72+.045*sin(TIME*3.5)+max(grain,0.)*.85);
	c *= mix(.55,1.,smoothstep(-.56,.03,position.y));
	if (fade<.98) {
#ifdef MILL_CUTAWAY
		if (position.y<1.35 || position.y>2.85) discard;
		vec2 diff = (VIEW_MATRIX * vec4(position-lower,0.)).xy;
		float cutout = length((diff-vec2(0.,.4))*vec2(.96,.66));
		if (cutout<.79) discard;
#endif
		c=mix(vec3(.022,.108,.139),c,fade);
	}
	ALBEDO = pow(max(c*attitude*shade,vec3(0.)),vec3(2.15));
}
