// Film makes a GIF from the pictures of a folder. They are in order, and each name ends with how long it
// stays, in milliseconds, as in 007-1500.png. A frame only has what changed, so that a page loads fast.
//
//	go run ./tools/film <folder> <file.gif>
package main

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("film <folder> <file.gif>")
	}
	if err := film(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func film(folder, to string) error {
	names, err := filepath.Glob(filepath.Join(folder, "*.png"))
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return errors.New("there are no pictures in " + folder)
	}
	slices.Sort(names)
	pictures, delays := make([]*image.RGBA, len(names)), make([]int, len(names))
	count := map[color.RGBA]int{}
	for i, name := range names {
		if pictures[i], err = picture(name); err != nil {
			return err
		}
		_, ms, _ := strings.Cut(strings.TrimSuffix(filepath.Base(name), ".png"), "-")
		stays, err := strconv.Atoi(ms)
		if err != nil {
			return fmt.Errorf("%s does not say how long it stays", name)
		}
		delays[i] = stays / 10
		for at := 0; at < len(pictures[i].Pix); at += 4 {
			count[pixel(pictures[i], at)]++
		}
	}
	colours := few(count, 255)
	const same = 255 // the last one is transparent: what was there stays
	palette := make(color.Palette, 0, 256)
	for _, c := range colours {
		palette = append(palette, c)
	}
	for len(palette) < 256 {
		palette = append(palette, color.RGBA{})
	}
	nearest := make(map[color.RGBA]uint8, len(count))
	for c := range count {
		nearest[c] = uint8(palette[:len(colours)].Index(c)) //nolint:gosec // there are 255 at most
	}
	all := &gif.GIF{}
	for i, now := range pictures {
		changed := now.Bounds()
		if i > 0 {
			changed = difference(pictures[i-1], now)
		}
		if changed.Empty() {
			all.Delay[len(all.Delay)-1] += delays[i]
			continue
		}
		frame := image.NewPaletted(changed, palette)
		for y := changed.Min.Y; y < changed.Max.Y; y++ {
			for x := changed.Min.X; x < changed.Max.X; x++ {
				at := now.PixOffset(x, y)
				c := pixel(now, at)
				if i > 0 && pixel(pictures[i-1], at) == c {
					frame.SetColorIndex(x, y, same)
				} else {
					frame.SetColorIndex(x, y, nearest[c])
				}
			}
		}
		all.Image, all.Delay, all.Disposal = append(all.Image, frame), append(all.Delay, delays[i]), append(all.Disposal, gif.DisposalNone)
	}
	f, err := os.Create(to)
	if err != nil {
		return err
	}
	return errors.Join(gif.EncodeAll(f, all), f.Close())
}

func picture(name string) (*image.RGBA, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	p, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	flat := image.NewRGBA(p.Bounds())
	draw.Draw(flat, flat.Bounds(), p, p.Bounds().Min, draw.Src)
	return flat, nil
}

func pixel(p *image.RGBA, at int) color.RGBA {
	return color.RGBA{R: p.Pix[at], G: p.Pix[at+1], B: p.Pix[at+2], A: 255}
}

// difference is the smallest rectangle with all that changed.
func difference(was, now *image.RGBA) image.Rectangle {
	var changed image.Rectangle
	for y := range now.Rect.Dy() {
		for x := range now.Rect.Dx() {
			if at := now.PixOffset(x, y); pixel(was, at) != pixel(now, at) {
				changed = changed.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return changed
}

type shade struct {
	color.RGBA
	times int
}

func (s shade) part(n int) uint8 { return [3]uint8{s.R, s.G, s.B}[n] }

// few finds the colours that say the most. It cuts the group with the widest difference in two, until
// there are enough groups, and takes the most used colour of each one, so that a background stays exact.
func few(count map[color.RGBA]int, most int) []color.RGBA {
	all := make([]shade, 0, len(count))
	for c, times := range count {
		all = append(all, shade{c, times})
	}
	groups := [][]shade{all}
	for len(groups) < most {
		widest, by, part := -1, 0, 0
		for i, g := range groups {
			for n := range 3 {
				low, high := uint8(255), uint8(0)
				for _, s := range g {
					low, high = min(low, s.part(n)), max(high, s.part(n))
				}
				if high > low && int(high-low) > by {
					widest, by, part = i, int(high-low), n
				}
			}
		}
		if widest < 0 {
			break // every group has only one colour
		}
		g := groups[widest]
		slices.SortFunc(g, func(a, b shade) int {
			return cmp.Or(cmp.Compare(a.part(part), b.part(part)), cmp.Compare(a.R, b.R), cmp.Compare(a.G, b.G), cmp.Compare(a.B, b.B))
		})
		middle := (int(g[0].part(part)) + int(g[len(g)-1].part(part)) + 1) / 2
		cut := slices.IndexFunc(g, func(s shade) bool { return int(s.part(part)) >= middle })
		groups[widest] = g[:cut]
		groups = append(groups, g[cut:])
	}
	colours := make([]color.RGBA, len(groups))
	for i, g := range groups {
		colours[i] = slices.MaxFunc(g, func(a, b shade) int {
			return cmp.Or(cmp.Compare(a.times, b.times), cmp.Compare(a.R, b.R), cmp.Compare(a.G, b.G), cmp.Compare(a.B, b.B))
		}).RGBA
	}
	return colours
}
