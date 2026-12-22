import sqlite3


def find_user(db_path, username):
    """Look up a user row by name."""
    conn = sqlite3.connect(db_path)
    try:
        cur = conn.execute("SELECT * FROM users WHERE name = '" + username + "'")
        return cur.fetchone()
    except:
        return None
