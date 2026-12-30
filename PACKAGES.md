# What's in Scrith

Every package, by what you'd want it for. A name takes you to the package's own page,
which sits beside the code and says where to start reading. To import one, put
`github.com/slayer-engine/scrith/` in front of it.

If you're new, read [`maths`](maths/PACKAGE.md), [`scene/shape`](scene/shape/PACKAGE.md),
[`materials`](materials/PACKAGE.md) and [`scene/thing`](scene/thing/PACKAGE.md), in that
order. The rest will make sense after them.

## Shapes

- **[`maths`](maths/PACKAGE.md):** points, directions, rays, boxes and turns, and places
  that sit inside other places. Light too, as amounts of red, green and blue. Nearly
  everything here is written with it.
- **[`maths/noise`](maths/noise/PACKAGE.md):** chance that you can have again. Give it the
  same number and it's irregular in the same way.
- **[`maths/hexes`](maths/hexes/PACKAGE.md):** hexagons over a floor, a ball or a band, and
  which one you're standing in.
- **[`scene/shape`](scene/shape/PACKAGE.md):** balls, floors, tubes, meshes and hills, and
  the two questions that every shape answers: how far am I from you, and where does this
  ray meet you?
- **[`scene/shape/warp`](scene/shape/warp/PACKAGE.md):** pipes along a curve, skins
  stretched between curves, holes, grooves, and one thing melted into another. It looks a
  shape over before it hands it to you.
- **[`scene/shape/globe`](scene/shape/globe/PACKAGE.md):** a ball the size of a planet that
  is right to a nanometre, whether you're standing on it or in orbit.
- **[`mesh`](mesh/PACKAGE.md):** triangles. It checks them, finds the one a ray hits
  without trying them all, and can paint them, or bend them in the wind.
- **[`mesh/cast`](mesh/cast/PACKAGE.md):** a mesh made out of a tiling of hexagons, so that
  the ground and its tiles are the same thing.
- **[`scene/voxel`](scene/voxel/PACKAGE.md):** things built of cubes, and smooth skins drawn
  over them.
- **[`scene/voxel/carve`](scene/voxel/carve/PACKAGE.md):** a block, and a list of what to
  fill and what to carve away, in order.
- **[`scene/voxel/vox`](scene/voxel/vox/PACKAGE.md):** reads and writes MagicaVoxel's files.
- **[`scene/assembly`](scene/assembly/PACKAGE.md):** parts hung on mounts, the joints that
  move them, and whether each pin fits its hole.
- **[`scene/autopopulate`](scene/autopopulate/PACKAGE.md):** you name what might grow in a
  region, and it says which of them stands where.
- **[`printcheck`](printcheck/PACKAGE.md):** could a printer make this? It looks for leaks,
  thin walls, overhangs and hollows that nothing can drain out of. It changes nothing.
- **[`repair`](repair/PACKAGE.md):** mends a broken mesh or a scan, if you ask it to, and
  marks every triangle that it had to make up.

## What things are made of

- **[`materials`](materials/PACKAGE.md):** metals, alloys, semiconductors and water: what's
  in them, how heavy they are and what they do with light, with the source of each number.
- **[`materials/fibre`](materials/fibre/PACKAGE.md):** one hair, and where the light goes
  that hits it.
- **[`materials/tissue`](materials/tissue/PACKAGE.md):** light that goes into something thin
  and layered, and how much comes out at the back.
- **[`scene/thing`](scene/thing/PACKAGE.md):** a shape, a material and a place, made into
  something that can be in a scene. It has the motions as well (turning, growing, going
  round something else) and the world that holds everything.
- **[`scene/texture`](scene/texture/PACKAGE.md):** patterns that go all the way through:
  wood, stone, cloth, asphalt, stained glass, lava, the lights of a city from above.
- **[`scene/swatches`](scene/swatches/PACKAGE.md):** the paint box the first scenes were
  painted from.

## Light and colour

- **[`radiance`](radiance/PACKAGE.md):** how much light something gives off for being hot.
- **[`spectrum`](spectrum/PACKAGE.md):** light sorted by wavelength, sunlight for one, and
  what red, green and blue it comes to.
- **[`spectrum/lines`](spectrum/lines/PACKAGE.md):** the colour that an element burns.
- **[`observer`](observer/PACKAGE.md):** what a light looks like to a human eye.
- **[`scatter/rayleigh`](scatter/rayleigh/PACKAGE.md):** how air scatters light. It's why
  the sky is blue.
- **[`scatter/mie`](scatter/mie/PACKAGE.md):** how a drop or a grain of dust does it. It's
  why clouds are white.
- **[`film`](film/PACKAGE.md):** lamps and cameras. The sun, floods, spots and lasers on one
  side, pinholes and real lenses on the other.

## Air and sky

- **[`elements/air`](elements/air/PACKAGE.md):** a planet's air from the ground up, Earth's
  and Venus's to begin with, and the light that comes down through it.
- **[`elements/air/sky`](elements/air/sky/PACKAGE.md):** the colour of the sky in every
  direction, by sun or by moon, through twilight and into the dark.
- **[`elements/air/skylight`](elements/air/skylight/PACKAGE.md):** the same question asked of
  one wavelength, at any height.
- **[`elements/air/moonlight`](elements/air/moonlight/PACKAGE.md):** how bright a full moon is.
- **[`elements/air/skyglow`](elements/air/skyglow/PACKAGE.md):** the glow over a city at
  night, made of the city's own lights.
- **[`scene/sky`](scene/sky/PACKAGE.md):** whatever is behind everything: a plain sky, stars,
  the real stars, clouds.
- **[`scene/medium`](scene/medium/PACKAGE.md):** things you can see into: smoke, clouds,
  gas giants, aurora, the flame behind a jet.
- **[`scene/gas`](scene/gas/PACKAGE.md):** what a gas takes out of the light and what it
  gives back, colour by colour.
- **[`elements/earth/weather`](elements/earth/weather/PACKAGE.md):** wind on a planet that
  turns. Nobody places the storms. They come out of the flow.

## Water

- **[`elements/water/arid`](elements/water/arid/PACKAGE.md):** the sea, the lake and the
  shore. This is where to ask for water.
- **[`elements/water/arid/oceantex`](elements/water/arid/oceantex/PACKAGE.md):** the sea from
  published formulas, seen from anywhere between the beach and orbit.
- **[`elements/water/wake`](elements/water/wake/PACKAGE.md):** the waves that something
  leaves behind it, from its shape and its speed. It was never told what a boat is.
- **[`elements/water/spray`](elements/water/spray/PACKAGE.md):** the water it throws in the
  air when it drives into a wave.
- **[`elements/water/foam`](elements/water/foam/PACKAGE.md):** white water, and the lace it
  opens into as it goes.
- **[`elements/water/whitecap`](elements/water/whitecap/PACKAGE.md):** which waves break when
  the wind gets up.
- **[`elements/water/wet`](elements/water/wet/PACKAGE.md):** how far up a hull the water has
  been, and how long it takes to dry.
- **[`elements/water/dapple`](elements/water/dapple/PACKAGE.md):** the net of light on the
  bottom, and the one that plays up the side of a boat.

## Fire and smoke

- **[`elements/fire/flame`](elements/fire/flame/PACKAGE.md):** the light of hot soot, and how
  a flame puffs: a match quickly, a bonfire slowly.
- **[`elements/fire/plume`](elements/fire/plume/PACKAGE.md):** the smoke over it, carried up
  by its own heat.
- **[`elements/fire/embers`](elements/fire/embers/PACKAGE.md):** sparks that fly and cool, and
  fireworks.
- **[`elements/fire/firefront`](elements/fire/firefront/PACKAGE.md):** what catches when,
  where you've said how it spreads.
- **[`elements/fire/fuelbed`](elements/fire/fuelbed/PACKAGE.md):** what's left to burn, and
  how hot it is.

## Ground

- **[`elements/earth/titan`](elements/earth/titan/PACKAGE.md):** the ground of a whole world,
  from real maps as far as they go and made up from there down.
- **[`elements/earth/titan/over`](elements/earth/titan/over/PACKAGE.md):** detail finer than
  the map, with every surveyed height left where the survey put it.
- **[`elements/earth/titan/terrace`](elements/earth/titan/terrace/PACKAGE.md):** terraces cut
  into a slope the way they're really built: what's dug out above is filled in below.
- **[`elements/earth/terrain`](elements/earth/terrain/PACKAGE.md):** reads big survey files
  a tile at a time, and makes hills of them.
- **[`elements/earth/strew`](elements/earth/strew/PACKAGE.md):** stones lying about, many
  small ones and a few big ones, more of them where it's steep.
- **[`elements/earth/biome`](elements/earth/biome/PACKAGE.md):** seas, coasts, forests and
  deserts, from how high it is and how wet.
- **[`elements/earth/weathering`](elements/earth/weathering/PACKAGE.md):** what happens to a
  place: rain, soot, moss, rust, spray paint, nobody living there any more.
- **[`elements/earth/planet`](elements/earth/planet/PACKAGE.md):** a planet from far away:
  its layers of haze and cloud, its storms and its rings.
- **[`elements/earth/occultation`](elements/earth/occultation/PACKAGE.md):** how thick a ring
  is, from a star that went behind it.

## Going places

- **[`waypoints`](waypoints/PACKAGE.md):** a route, and where you are along it at any moment:
  how fast, how high and which way up.
- **[`waypoints/frame`](waypoints/frame/PACKAGE.md):** what "here" means: on the ground, on a
  planet that turns, or in space beside it.

## Sound

- **[`music/cheeptune`](music/cheeptune/PACKAGE.md):** a score, and a machine to play it on.
  One of the machines is a Game Boy.
- **[`music/beats`](music/beats/PACKAGE.md):** finds the pulse in a recording, for a person
  to put right.
- **[`music/cuesheet`](music/cuesheet/PACKAGE.md):** lets the music move things: anything in a
  scene, by the bar and the beat.
- **[`scene/cue`](scene/cue/PACKAGE.md):** everything in a shot that can be heard, and when,
  written by whatever draws it and read by whatever plays it.

## Waves and flows, for their own sake

Each of these can be checked against its own equations, and most of them run on the
graphics card too.

- **[`simulation/waves`](simulation/waves/PACKAGE.md):** waves of any kind, at any moment,
  before or after now.
- **[`simulation/flow`](simulation/flow/PACKAGE.md):** a flat fluid that swirls.
- **[`simulation/optics`](simulation/optics/PACKAGE.md):** light as a wave: what comes through
  a slit.
- **[`simulation/gravitational`](simulation/gravitational/PACKAGE.md):** weak gravitational
  waves going by.
- **[`simulation/spectral`](simulation/spectral/PACKAGE.md):** the Fourier transform that the
  others lean on.

## The graphics card

- **[`metal`](metal/PACKAGE.md):** Go talking to Apple's Metal. You bring a kernel as text,
  it's compiled when you open it, and there's nothing else to install.
- **[`scene/drawable`](scene/drawable/PACKAGE.md):** what the card can't draw of a thing, and
  what to do about it. You can ask without having a card.
- **[`maths/strategies/scrooge`](maths/strategies/scrooge/PACKAGE.md):** nothing gets made
  until a picture asks for it, and nothing finer than the picture can show.
- **[`maths/strategies`](maths/strategies/PACKAGE.md):** what a camera can see, and which of
  ten thousand lamps are worth asking.
- **[`scene/footprint`](scene/footprint/PACKAGE.md):** how much of a picture something takes
  up.
- **[`scene/storage`](scene/storage/PACKAGE.md):** how much memory something takes up.
- **[`render/frame`](render/frame/PACKAGE.md):** a picture before it's developed: light, and
  how far away it came from.
- **[`trace/extant`](trace/extant/PACKAGE.md):** the names of the ways to draw.

## Keeping house

- **[`assess`](assess/PACKAGE.md):** says what's wrong with something, where, and by how
  much, in a way that whoever made it can act on, person or agent.
- **[`research`](research/PACKAGE.md):** published numbers, by name, so that nobody has a copy
  of their own.
- **[`diskcache`](diskcache/PACKAGE.md):** remembers what was worked out before, and only for
  exactly the same question.
- **[`observability`](observability/PACKAGE.md):** counters and timings, if you turn them on.
- **[`slayerconfig`](slayerconfig/PACKAGE.md):** reads Slayer's settings file, and refuses one
  it doesn't understand.
  [`slayerconfig/configtest`](slayerconfig/configtest/PACKAGE.md) keeps tests away from yours.

A folder with `mock` in its name holds what the tests stand in for something real.
