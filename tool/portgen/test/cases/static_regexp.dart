class Names {
  static final RegExp _positional = RegExp(r'^\$[1-9]\d*$');
  static final int limit = 3;

  static bool isPositional(String name) => _positional.hasMatch(name);

  bool check(String name) => Names._positional.hasMatch(name) && name.length < limit;
}

extension DigitNames on String {
  static final RegExp _digits = RegExp(r'^\d+$');

  static bool allDigits(String name) => _digits.hasMatch(name);
}
