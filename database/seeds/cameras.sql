INSERT INTO cameras (name, brand, type, sensor_type, max_photo_res, max_video_res, max_fps, has_adjustable_aperture, aperture_range, iso_range, color_profiles, has_nd_filter, stabilization)
VALUES
    ('DJI Osmo Action 5 Pro', 'DJI', 'action', '1/1.3" CMOS', '40MP', '4K', 120, false, NULL, '100-12800', 'D-Log M,D-Cinelike,Normal,HLG', false, 'RockSteady 3.0+, HorizonSteady'),
    ('Sony A7 IV', 'Sony', 'mirrorless', 'Full-Frame 33MP Exmor R CMOS', '33MP', '4K', 120, true, 'f/1.4-f/22 (lens dependent)', '100-51200', 'S-Log3,S-Cinetone,HLG,Standard', false, '5-axis IBIS'),
    ('iPhone 16 Pro', 'Apple', 'smartphone', '48MP 1/1.28" quad-pixel', '48MP', '4K', 120, false, NULL, 'Auto (ISO 50-6400)', 'Standard,Apple Log,Cinematic', false, 'Sensor-shift OIS, Action Mode'),
    ('GoPro Hero 13 Black', 'GoPro', 'action', '1/1.9" CMOS', '27MP', '5.3K', 120, false, NULL, '100-6400', 'GP-Log,Natural,Vibrant,Flat', true, 'HyperSmooth 6.0'),
    ('Canon EOS R6 Mark II', 'Canon', 'mirrorless', 'Full-Frame 24.2MP CMOS', '24.2MP', '4K', 60, true, 'f/1.2-f/22 (lens dependent)', '100-102400', 'Canon Log 3,C-Log,HDR PQ,Standard', false, '5-axis IBIS up to 8 stops')
ON CONFLICT (name) DO NOTHING;
