import pytest

from dari_model.sources import MalformedRow, wikisql_messages


def test_wikisql_row_becomes_a_user_question_and_assistant_sql():
    row = {"text": "table: t1\ncolumns: Name, Age\nQ: Who is 30?\nA: SELECT Name FROM t1 WHERE Age = 30"}
    assert wikisql_messages(row) == [
        {"role": "user", "content": "table: t1\ncolumns: Name, Age\nQ: Who is 30?"},
        {"role": "assistant", "content": "SELECT Name FROM t1 WHERE Age = 30"},
    ]


@pytest.mark.parametrize(
    "text",
    [
        pytest.param("table: t1\ncolumns: Name\nQ: Who?", id="rejects a row without an answer marker"),
        pytest.param("table: t1\ncolumns: Name\nQ: Who?\nA:   ", id="rejects a row with an empty answer"),
        pytest.param("\nA: SELECT 1", id="rejects a row with an empty question"),
    ],
)
def test_wikisql_rejects_malformed_rows(text):
    with pytest.raises(MalformedRow):
        wikisql_messages({"text": text})
