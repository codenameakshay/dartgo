class DepthLimit implements Exception {}

int recurse(int depth) {
  try {
    if (depth == 0) throw DepthLimit();
    return recurse(depth - 1);
  } on DepthLimit {
    if (depth == 3) return 42;
    rethrow;
  }
}
