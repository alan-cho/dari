import pytest

from dari_model.scoring import exact_matches, final_losses


@pytest.mark.parametrize(
    "expected, reply, matched",
    [
        pytest.param("SELECT Name FROM t", "SELECT Name FROM t", 1, id="matches identical sql"),
        pytest.param("SELECT Name FROM t", "  select name\nFROM t ", 1, id="ignores case and whitespace"),
        pytest.param("SELECT Name FROM t", "SELECT Age FROM t", 0, id="rejects different sql"),
        pytest.param("SELECT Name FROM t", "Sure! SELECT Name FROM t", 0, id="rejects extra prose around the sql"),
    ],
)
def test_exact_matches(expected, reply, matched):
    assert exact_matches([expected], [reply]) == matched


def test_exact_matches_refuses_mismatched_lengths():
    with pytest.raises(ValueError):
        exact_matches(["a", "b"], ["a"])


def test_final_losses_take_the_last_train_and_validation_report():
    log = (
        "Trainable parameters: 0.193% (8.116M/4205.750M)\n"
        "  \x1b[1miter   train_loss     tok/s     tokens\x1b[0m\n"
        "  \x1b[38;5;244m   1\x1b[0m    \x1b[1;35mval\x1b[0m \x1b[1m1.491\x1b[0m    0.37s\n"
        "\x1b[1;34mtrain\x1b[0m 10% \r"
        "  \x1b[38;5;244m  10\x1b[0m    \x1b[1m0.489\x1b[0m \x1b[32m▼\x1b[0m       53      1.4k\n"
        "  \x1b[38;5;244m 200\x1b[0m    \x1b[1;35mval\x1b[0m \x1b[1m0.049\x1b[0m    0.55s\n"
        "\x1b[1;34mtrain\x1b[0m 100% \r"
        "  \x1b[38;5;244m 200\x1b[0m    \x1b[1m0.059\x1b[0m \x1b[31m▲\x1b[0m       64      4.1k\n"
    )
    assert final_losses(log) == {"train": 0.059, "valid": 0.049}


def test_final_losses_are_missing_when_training_never_reported():
    assert final_losses("Loading model\n") == {"train": None, "valid": None}
