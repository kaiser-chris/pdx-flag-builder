Material Symbols Outlined
=========================

From https://github.com/google/material-design-icons (variablefont), licensed
under the Apache License 2.0; LICENSE.txt is the licence as it was downloaded
with the font.

MaterialSymbolsOutlined[FILL,GRAD,opsz,wght].ttf is the whole font, with every
one of its four thousand icons, and the .codepoints file beside it lists the
code point of each icon by name. Both are kept here for reference only: the
application never loads them.

MaterialSymbolsOutlined-Subset.ttf is what the application embeds: the whole
font set to its regular style and cut down to the icons the interface draws,
which is why it is a few kilobytes rather than ten megabytes.

The icons in it, by name and the code point the font maps them to:

    warning                  U+E002
    library_add              U+E02E
    content_copy             U+E14D
    content_paste            U+E14F
    link                     U+E157
    link_off                 U+E16F
    folder                   U+E2C7
    create_new_folder        U+E2CC
    chevron_right            U+E5CC
    expand_more              U+E5CF
    arrow_upward             U+E5D8
    arrow_downward           U+E5DB
    delete                   U+E872
    lock                     U+E897
    visibility               U+E8F4
    visibility_off           U+E8F5

Some icons have more than one code point, and the .codepoints file lists the
newest. Any of them works, as long as the code in internal/gui/fonts.go asks
for the one the subset holds.

To add one, look its code point up in the .codepoints file, then set the whole
font to its regular style and cut it down with fonttools
(py -m pip install fonttools):

    py -m fontTools.varLib.instancer "MaterialSymbolsOutlined[FILL,GRAD,opsz,wght].ttf" \
        FILL=0 GRAD=0 opsz=24 wght=400 -o regular.ttf
    py -m fontTools.subset regular.ttf \
        --output-file=MaterialSymbolsOutlined-Subset.ttf \
        --unicodes=E002,E02E,E14D,E14F,E157,E16F,E2C7,E2CC,E5CC,E5CF,E5D8,E5DB,E872,E897,E8F4,E8F5,<the new one> \
        --layout-features= --name-IDs='*' --name-legacy --notdef-outline

The names are kept so that the copyright notice travels with the font, and the
layout features are dropped because the gallery's ligature names, which is all
they are there for, are of no use to an interface that asks for code points.
