class N {
  N? next;
  int? v;
  String? s;
}

int? depth(N? n) => n?.next?.v;

int orZero(N? n) => n?.v ?? 0;

String name(N n) {
  n.s ??= 'x';
  return n.s!;
}

int bang(int? x) => x! + 1;

int? maybe(bool b) => b ? 1 : null;

bool isNull(String? s) => s == null;
