package main

// รายชื่อตลับ เพิ่มเกมใหม่ให้เติมต่อท้ายที่นี่
var carts = []Cart{
	{
		ID: "tank", Name: [2]string{"รถถังพิทักษ์สวน", "Orchard Tanks"},
		Tag:  [2]string{"ขับรถถังปกป้องราชาทุเรียนจากกองทัพแมลง", "Guard the Durian King from an army of bugs"},
		A:    [2]string{"ยิง (กดค้างได้)", "Fire (hold to repeat)"},
		B:    [2]string{"วางกับระเบิดหนาม", "Drop a thorn mine"},
		How:  [][2]string{{"ลังผลไม้ยิงแตกได้ หินยิงไม่แตก กระสุนข้ามน้ำได้แต่รถข้ามไม่ได้", "Crates break, rock doesn't. Shells cross water, tanks can't."}, {"แมลงที่มีกรอบทองกะพริบจะทิ้งของช่วยไว้ให้", "Bugs with a flashing gold frame drop power-ups."}},
		Body: rgb(0x58b368), Edge: rgb(0xa5dd7a), Label: tankLabel, Tune: "tank", New: newTank, Warm: func() { tankWarm(0) },
		Modes: []Mode{
			{[2]string{"ช่วยกันป้องกัน", "Defend together"}, [2]string{"8 ด่าน คนละ 4 ชีวิต ยืมชีวิตเพื่อนได้ แพ้แล้วลองด่านเดิมใหม่ได้ 3 ครั้ง", "8 stages, 4 lives each, share lives, 3 retries"}, [4]string{"ป้องกันราชาทุเรียน", "Defend the king", "8 ด่าน แพ้แล้วลองด่านเดิมใหม่ได้ 3 ครั้ง", "8 stages, 3 retries"}, false},
			{[2]string{"ดวลกันเอง", "Duel"}, [2]string{"ยิงโดนอีกฝ่ายครบ 5 ครั้งก่อนชนะ", "First to 5 hits wins"}, [4]string{}, true},
		},
	},
	{
		ID: "hop", Name: [2]string{"เงาะกับมังคุดผจญภัย", "Rambutan & Mangosteen"},
		Tag:  [2]string{"วิ่ง กระโดด เหยียบแมลง แล้วไปตีระฆังปลายทาง", "Run, jump, stomp bugs and ring the bell at the end"},
		A:    [2]string{"กระโดด (กดค้างกระโดดสูง)", "Jump (hold to go higher)"},
		B:    [2]string{"พุ่ง ชนลังไม้และแมลงให้กระจาย", "Dash through crates and bugs"},
		How:  [][2]string{{"ยืนบนหัวเพื่อนแล้วกระโดด จะขึ้นที่สูงกว่าปกติได้", "Stand on your friend's head to jump higher."}, {"หมดหัวใจแล้วกลับมาได้ที่โคมถัดไป", "Out of hearts? You return at the next lantern."}},
		Body: rgb(0xe5484d), Edge: rgb(0xf58fb5), Label: hopLabel, Tune: "hop", New: newHop,
		Modes: []Mode{
			{[2]string{"ผจญภัยด้วยกัน", "Adventure together"}, [2]string{"5 ด่าน คนละ 3 หัวใจ เริ่มใหม่ได้ 3 ครั้ง", "5 levels, 3 hearts each, 3 continues"}, [4]string{"ผจญภัย", "Adventure", "5 ด่าน เหยียบแมลงแล้วไปตีระฆังปลายทาง", "5 levels, reach the bell at the end"}, false},
			{[2]string{"แข่งเก็บหิ่งห้อย", "Firefly race"}, [2]string{"ด่านเดียวกัน แต่คะแนนใครคะแนนมัน พุ่งชนแย่งกันได้", "Same levels, separate scores, dash to steal"}, [4]string{}, true},
		},
	},
	{
		ID: "boom", Name: [2]string{"ประทัดป่วนงานวัด", "Firecracker Fair"},
		Tag:  [2]string{"วางประทัดระเบิดลัง ดักอีกฝ่ายให้จนมุม", "Blast crates and trap your rival at the temple fair"},
		A:    [2]string{"วางประทัด", "Place a firecracker"},
		B:    [2]string{"กระโดดข้ามหนึ่งช่อง (รอสักครู่จึงใช้ซ้ำได้)", "Hop over one tile (needs a short rest)"},
		How:  [][2]string{{"ลังที่แตกอาจมีของช่วย: ประทัดเพิ่ม แรงขึ้น เร็วขึ้น เกราะ", "Crates may hide extra crackers, range, speed or a shield."}, {"ครบ 75 วินาที กำแพงจะเริ่มบีบเข้ามา", "After 75 seconds the walls start closing in."}},
		Body: rgb(0xf58a3c), Edge: rgb(0xffd166), Label: boomLabel, Tune: "boom", New: newBoom, Warm: func() { prewarm("fair") },
		Modes: []Mode{
			{[2]string{"ดวลตัวต่อตัว", "Duel"}, [2]string{"ใครชนะ 3 ยกก่อนได้แชมป์", "First to 3 rounds"}, [4]string{}, true},
			{[2]string{"ดวลรวมแมลง 2 ตัว", "Free for all with 2 bugs"}, [2]string{"ต่างคนต่างสู้ มีแมลงมาร่วมป่วน", "Everyone for themselves, two bugs join in"}, [4]string{"สู้แมลง ต่างคนต่างสู้", "Free for all", "ทุกตัวเป็นคู่แข่ง ใครชนะ 3 ยกก่อนได้แชมป์", "Everyone is a rival. First to 3 rounds"}, false},
			{[2]string{"รวมทีมสู้แมลง", "Team up against the bugs"}, [2]string{"สู้กับทีมแมลงสองตัว ประทัดเพื่อนก็โดนนะ", "Beat the two bugs. A friend's blast still hurts"}, [4]string{"สู้ทีมแมลง", "Beat the bug team", "แมลงสองตัวเป็นทีมเดียวกัน ชนะ 3 ยกก่อนได้แชมป์", "The two bugs team up. First to 3 rounds"}, false},
		},
	},
	{
		ID: "kite", Name: [2]string{"ฝูงบินว่าว", "Kite Squadron"},
		Tag:  [2]string{"ขี่ว่าวจุฬากับปักเป้า ลุยฝูงแมลงและหัวหน้าด่าน", "Ride two Thai kites against swarms and bosses"},
		A:    [2]string{"ยิง (กดค้างได้)", "Fire (hold to repeat)"},
		B:    [2]string{"ขึงสายป่านคมระหว่างว่าวสองตัว", "Stretch a cutting string between the kites"},
		How:  [][2]string{{"สายป่านตัดได้ทั้งแมลงและกระสุน ขยับให้พาดผ่านศัตรู", "The string cuts bugs and bullets. Sweep it across them."}, {"ยิงโคมลอยเพื่อเอาของช่วย", "Shoot floating lanterns for power-ups."}},
		Body: rgb(0xa35bd0), Edge: rgb(0xf58fb5), Label: kiteLabel, Tune: "kite", New: newKite, Warm: func() { prewarm(bgNames(5)...) },
		Modes: []Mode{
			{[2]string{"บินคู่กัน", "Fly together"}, [2]string{"3 ด่าน 3 หัวหน้าด่าน คนละ 3 ชีวิต ยืมกันได้", "3 stages, 3 bosses, 3 lives each, lives can be shared"}, [4]string{"ลุยฝูงแมลง", "Fly the campaign", "3 ด่าน 3 หัวหน้าด่าน", "3 stages, 3 bosses"}, false},
			{[2]string{"แข่งเก็บแต้ม", "Score race"}, [2]string{"ด่านเดียวกัน จบแล้วใครแต้มมากกว่าชนะ", "Same stages, highest score wins"}, [4]string{}, true},
		},
	},
	{
		ID: "snake", Name: [2]string{"นาคน้อยกินผลไม้", "Little Nagas"},
		Tag:  [2]string{"เลื้อยเก็บผลไม้ให้ตัวยาว แต่อย่าชนอะไรเข้า", "Slither, eat fruit, grow long and never crash"},
		A:    [2]string{"เร่งความเร็ว", "Speed up"},
		B:    [2]string{"พ่นไฟ (เสียหางหนึ่งข้อ)", "Breathe fire (costs one tail link)"},
		How:  [][2]string{{"ไฟเผาลังกับแมลงได้ ตอนดวลใช้ตัดหางอีกฝ่ายได้", "Fire burns crates and bugs. In a duel it cuts tails."}, {"ผลสีทองเติมแรงเร่งเต็ม และได้แต้มมากกว่า", "Golden fruit refills your speed and scores more."}},
		Body: rgb(0x2fa88c), Edge: rgb(0x9cf0c8), Label: snakeLabel, Tune: "snake", New: newSnake, Warm: func() { prewarm("snfloor0", "snfloor1", "snfloor2") },
		Modes: []Mode{
			{[2]string{"ช่วยกันกิน", "Feast together"}, [2]string{"8 ด่าน ใช้หัวใจร่วมกัน 5 ดวง เก็บผลไม้ให้ครบ", "8 stages, 5 shared hearts, eat enough fruit"}, [4]string{"กินให้ครบ", "Fruit feast", "8 ด่าน หัวใจ 5 ดวง เก็บผลไม้ให้ครบ", "8 stages, 5 hearts, eat enough fruit"}, false},
			{[2]string{"ดวลหาง", "Tail duel"}, [2]string{"ใครชนก่อนแพ้ ชนะ 3 ยกก่อนได้แชมป์", "Crash and lose. First to 3 rounds"}, [4]string{}, true},
		},
	},
	{
		ID: "race", Name: [2]string{"ตุ๊กตุ๊กซิ่ง", "Tuk-Tuk Dash"},
		Tag:  [2]string{"ซิ่งตุ๊กตุ๊กทางตรง หลบกรวย ลัง รถแมลง และควาย", "Dash down a straight road, dodging cones, crates, bugs and buffalo"},
		A:    [2]string{"กระโดดข้ามของเตี้ย", "Hop over low things"},
		B:    [2]string{"บีบแตร ให้รถกับควายหลบ", "Honk, cars and buffalo move"},
		How:  [][2]string{{"รถวิ่งเอง แค่กดขึ้นลงเพื่อหลบ", "The car drives itself, just press up/down to dodge."}, {"พริกทำให้ชนทุกอย่างกระเด็น เกราะกันชนได้หนึ่งครั้ง", "A chili lets you smash through things. A shield takes one hit."}},
		Body: rgb(0x2f78d0), Edge: rgb(0x9cd4ff), Label: raceLabel, Tune: "race", New: newRace, Warm: func() { prewarm("road0", "road1", "road2", "road3", "road4", "road5") },
		Modes: []Mode{
			{[2]string{"ขับไปด้วยกัน", "Drive together"}, [2]string{"6 เส้นทาง เริ่มง่ายแล้วค่อยเร็วขึ้น คนละ 4 หัวใจ", "6 roads, easy at first, 4 hearts each"}, [4]string{"ขับให้ถึงบ้าน", "Drive home", "6 เส้นทาง เริ่มง่ายแล้วค่อยเร็วขึ้น 5 หัวใจ", "6 roads, easy at first, 5 hearts"}, false},
			{[2]string{"แข่งถึงเส้นชัย", "Race to the line"}, [2]string{"ชนแล้วถอยหลัง ใครชนะ 3 เส้นทางก่อนได้แชมป์", "Crashes set you back. First to win 3 roads"}, [4]string{}, true},
		},
	},
	{
		ID: "rocket", Name: [2]string{"บั้งไฟตะลุยอวกาศ", "Bang Fai Rockets"},
		Tag:  [2]string{"ขี่บั้งไฟยิงหินอวกาศและยานกระติ๊บ", "Ride bamboo rockets against moon rocks and rice-basket ships"},
		A:    [2]string{"ยิง (กดค้างได้)", "Fire (hold to repeat)"},
		B:    [2]string{"เกราะ (กดค้าง ใช้แรงเกราะ)", "Shield (hold, uses energy)"},
		How:  [][2]string{{"ซ้ายขวาหมุนตัว ขึ้นจุดไฟขับ ลงชะลอ ออกขอบจอแล้วโผล่อีกฝั่ง", "Left/right turn, up thrusts, down slows. Edges wrap around."}, {"หินก้อนใหญ่แตกเป็นก้อนเล็ก เกราะกระแทกหินได้", "Big rocks split. Your shield can ram them."}},
		Body: rgb(0x4a48b8), Edge: rgb(0xb0b4ff), Label: rocketLabel, Tune: "rocket", New: newRocket, Warm: func() { prewarm("space0", "space1", "space2") },
		Modes: []Mode{
			{[2]string{"ช่วยกันกวาดล้าง", "Clear the sky"}, [2]string{"10 รอบ มียานแม่ 2 ลำ คนละ 3 ชีวิต ยืมกันได้", "10 waves, 2 motherships, 3 lives each, shareable"}, [4]string{"กวาดล้างอวกาศ", "Clear the sky", "10 รอบ มียานแม่ 2 ลำ", "10 waves, 2 motherships"}, false},
			{[2]string{"ดวลรอบดวงอาทิตย์", "Duel around the sun"}, [2]string{"ยิงโดนอีกฝ่ายครบ 7 ครั้งก่อนชนะ", "First to 7 hits wins"}, [4]string{}, true},
		},
	},
	{
		ID: "maze", Name: [2]string{"เขาวงกตผีตาโขน", "Phi Ta Khon Maze"},
		Tag:  [2]string{"เก็บลูกชุบให้เกลี้ยงเขาวงกต ก่อนผีตาโขนจะจับได้", "Clear the maze of sweets before the masked ghosts get you"},
		A:    [2]string{"วิ่งเร็ว (ใช้แรง)", "Sprint (uses stamina)"},
		B:    [2]string{"ตีกลองให้ผีเต้น", "Beat the drum, ghosts dance"},
		How:  [][2]string{{"เก็บกลองที่มุมสนามไว้ใช้ได้สูงสุด 3 ใบ ตอนผีเต้นแตะเพื่อส่งกลับบ้าน", "Carry up to 3 drums. Tag a dancing ghost to send it home."}, {"ทางออกซ้ายขวากลางจอทะลุถึงกัน", "The side exits are linked."}},
		Body: rgb(0xc8487c), Edge: rgb(0xffb8d0), Label: mazeLabel, Tune: "maze", New: newMaze, Warm: func() { prewarm("maze0", "maze1", "maze2", "maze3") },
		Modes: []Mode{
			{[2]string{"ช่วยกันเก็บ", "Collect together"}, [2]string{"8 เขาวงกต คนละ 3 ชีวิต ยืมกันได้", "8 mazes, 3 lives each, lives can be shared"}, [4]string{"เก็บให้เกลี้ยง", "Clear the mazes", "8 เขาวงกต ระวังผีตาโขน", "8 mazes, mind the ghosts"}, false},
			{[2]string{"แข่งเก็บลูกชุบ", "Sweets race"}, [2]string{"3 เขาวงกต ใครเก็บได้มากกว่าชนะ", "3 mazes, most sweets wins"}, [4]string{}, true},
		},
	},
}
