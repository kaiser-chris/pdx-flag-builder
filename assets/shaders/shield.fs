#version 330

// Draws a coat of arms cut to the shape of a shield, the way Crusader Kings
// 3's coat of arms widgets do: the quad is the shield's mask, and the coat of
// arms is sampled through it.

in vec2 fragTexCoord;
in vec4 fragColor;

// The shield's mask: solid where the coat of arms shows. Its colour is a grey
// that shades the coat of arms, laid over it the way an image editor's overlay
// layer is.
uniform sampler2D texture0;

// The coat of arms, as composed into a render target, which is stored bottom
// up.
uniform sampler2D coatOfArms;

// Where the coat of arms sits in the shield: the part of it shown is scale of
// it across, centred on its middle moved by offset. Both are fractions of the
// coat of arms, as the game's files give them.
uniform vec2 coatOffset;
uniform vec2 coatScale;

// How strongly the mask's grey shades the coat of arms, from none to fully.
uniform float shading;

out vec4 finalColor;

vec3 overlay(vec3 base, vec3 blend) {
    vec3 dark = 2.0 * base * blend;
    vec3 light = 1.0 - 2.0 * (1.0 - base) * (1.0 - blend);

    return mix(dark, light, step(0.5, base));
}

void main() {
    vec4 mask = texture(texture0, fragTexCoord);

    vec2 uv = (fragTexCoord - 0.5) * coatScale + 0.5 + coatOffset;

    vec4 coat = vec4(0.0);
    if (uv.x >= 0.0 && uv.x <= 1.0 && uv.y >= 0.0 && uv.y <= 1.0) {
        coat = texture(coatOfArms, vec2(uv.x, 1.0 - uv.y));
    }

    vec3 shaded = mix(coat.rgb, overlay(coat.rgb, mask.rgb), shading);

    finalColor = vec4(shaded, coat.a * mask.a) * fragColor;
}
