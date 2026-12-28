-- Sample links. Codes are easy to type; generated codes are random.
INSERT INTO links (code, url, created_at) VALUES
    ('godocs1', 'https://go.dev/doc/', 1764547200000),
    ('sqlite1', 'https://www.sqlite.org/docs.html', 1764547200000),
    ('course1', 'https://academy.claude.com/courses/ai-native-sdlc-playbook', 1764547200000),
    ('example', 'https://example.com/', 1764547200000)
ON CONFLICT (code) DO NOTHING;
