int parse(String s) {
  try {
    return int.parse(s);
  } catch (e) {
    return -1;
  } finally {
    s.length;
  }
}
