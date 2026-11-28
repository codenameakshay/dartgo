f(bool c) {
  switch (1) {
    case 1:
      f(true);
    default:
      if (c) break;
      f(true);
  }
}
