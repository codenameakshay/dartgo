library root;
import 'lib1.dart' deferred as a;
class C { const C(int i); }
@C(a.x) main () {}
