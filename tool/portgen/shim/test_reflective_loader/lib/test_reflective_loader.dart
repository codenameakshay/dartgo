class _Marker {
  const _Marker();
}

const Object reflectiveTest = _Marker();
const Object failingTest = _Marker();
const Object skippedTest = _Marker();
const Object soloTest = _Marker();

void defineReflectiveSuite(void Function() define, {String name = ''}) {}

void defineReflectiveTests(Type type) {}
