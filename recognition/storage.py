class Jobs:
    def __init__(self, connection):
        self.connection = connection

    def start(self, key):
        self.connection.execute(
            "INSERT INTO jobs(document_id,status) VALUES(%s,'recognizing') ON CONFLICT DO NOTHING",
            (key,),
        )
        return self.connection.execute(
            "SELECT status,pages_ready FROM jobs WHERE document_id=%s", (key,)
        ).fetchone()

    def save(self, key, state, ready):
        self.connection.execute(
            "UPDATE jobs SET status=%s,pages_ready=GREATEST(pages_ready,%s) WHERE document_id=%s",
            (state, ready, key),
        )

