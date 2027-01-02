#!/bin/sh
# Runs a table of `format` invocations against the real `dart format` and `dartgo format`,
# each in a fresh copy of the same tree under /tmp/format-cli-parity, and compares stdout,
# stderr, the exit code and the resulting tree (contents, modes, links) byte for byte.
# usage: tool/format-cli-parity.sh [case-name-substring]
#
# Only the time in the summary line (`in 0.00 seconds`) is normalised. A case marked
# `handoff` is one dartgo gives to the real dart format: its stderr must start with the
# `dartgo: handing off to dart format:` line, which is removed before comparing. A case
# marked `stack` ends in a Dart stack trace on stderr: stderr is compared up to the first
# stack frame. Env: DARTGO_DART (default dart in PATH), FORMAT_PARITY_DIR,
# FORMAT_PARITY_REAL_ROOT (optional Flutter SDK checkout for JSON cases on real files).
# Needs the pinned dart_style (internal/formatcli/dart_style.pin). Exit 0 only when every
# case matches.
set -u
cd "$(dirname "$0")/.."
repo=$(pwd)
DART=${DARTGO_DART:-dart}
work=${FORMAT_PARITY_DIR:-/tmp/format-cli-parity}
filter=${1:-}
mkdir -p out
go build -o out/dartgo ./cmd/dartgo || exit 1
GO=$repo/out/dartgo

pin=$(sed -n 's/^dart_style=//p' internal/formatcli/dart_style.pin)
older=$(sed -n 's/^dart_sdk_older=//p' internal/formatcli/dart_style.pin | tr ' ' '\n' | cut -d: -f1 | tr '\n' ' ')
have=$("$DART" format --version 2>/dev/null)
case " $pin $older " in
  *" $have "*) ;;
  *) echo "format-cli-parity: dart format is $have, supported dart_style versions are $pin $older" >&2; exit 1 ;;
esac
grep -q "$pin" docs/format.md || { echo "format-cli-parity: docs/format.md does not mention the pinned dart_style $pin" >&2; exit 1; }
dart_ver=$("$DART" --version 2>&1 | sed -n 's/^Dart SDK version: \([0-9.]*\).*/\1/p')
before_3_12_2=0
if [ -n "$dart_ver" ]; then
  dmaj=$(echo "$dart_ver" | cut -d. -f1)
  dmin=$(echo "$dart_ver" | cut -d. -f2)
  dpat=$(echo "$dart_ver" | cut -d. -f3)
  if [ "$dmaj" -lt 3 ] || { [ "$dmaj" -eq 3 ] && [ "$dmin" -lt 12 ]; } || { [ "$dmaj" -eq 3 ] && [ "$dmin" -eq 12 ] && [ "$dpat" -lt 2 ]; }; then
    before_3_12_2=1
  fi
fi

rm -rf "$work"
mkdir -p "$work/in"
IN=$work/in

w() { mkdir -p "$(dirname "$1")" && printf '%b' "$2" >"$1"; }

UNFMT='void  a( ){print( "é😀x" );}\n'
w "$IN/unfmt.dart" "$UNFMT"
w "$IN/fmt.dart" 'void a() {}\n'
w "$IN/bad.dart" 'void main( {\n'
w "$IN/crlf.dart" 'void  a( ){\r\n  print( 1 );}\r\n'
w "$IN/bom.dart" '\357\273\277void  a( ){}\n'
w "$IN/latin1.dart" '// \377\nvoid  a( ){}\n'
w "$IN/empty.dart" ''
w "$IN/ws.dart" '  \n\n'
w "$IN/nonl.dart" 'void  a( ){}'
w "$IN/comma.dart" 'var x = f(a, b,);\nvoid g() { h(argumentNumberOne, argumentNumberTwo, argumentNumberThree); }\n'
w "$IN/short.dart" '// @dart=3.6\nvoid  a( ){print( 1 );}\n'
w "$IN/selection_moves.dart" '  // before 😀\r\nvoid  f( ){print(   "a😀b"   ); /* after 😀\r\n  comment */}\r\n  \r\n'
w "$IN/stmt.dart" 'class A { void m() { if (a) b(); } }\n'

base() {
  w a.dart "$UNFMT"
  w ok.dart 'void ok() {}\n'
  w sub/b.dart 'class  B{}\n'
  w sub/deep/c.dart 'var  c=1;\n'
  w .hidden/h.dart 'var  h=1;\n'
  w sub/.cache/x.dart 'var  x=1;\n'
  w notes.txt 'void  t( ){}\n'
  mkdir -p empty
}
base_bad() { base; w bad.dart 'void main( {\n'; }
base_links() { base; ln -s a.dart link_file.dart; ln -s sub link_dir; ln -s missing.dart dangling.dart; }
base_ro() { base; w ro.dart 'var  r=1;\n'; chmod 444 ro.dart; }
base_ro_dir() { base; w rodir/r.dart 'var  r=1;\n'; chmod 555 rodir; }
base_order() { w B.dart 'var  b=1;\n'; w a.dart 'var  a=1;\n'; w "é.dart" 'var  e=1;\n'; w z.dart 'var  z=1;\n'; w sub/x.dart 'var  x=1;\n'; w sub-y/y.dart 'var  y=1;\n'; w sub.dart/q.dart 'var  q=1;\n'; w "😀.dart" 'var  u=1;\n'; w "ｚ.dart" 'var  f=1;\n'; }
base_enc() { w bom.dart '\357\273\277void  a( ){}\n'; w crlf.dart 'void  a( ){\r\n  print( 1 );}\r\n'; w cr.dart 'void  a( ){\r  print( 1 );}\r'; w nonl.dart 'void  a( ){}'; w empty.dart ''; w ws.dart '  \n\n'; w latin1.dart '// \377\nvoid  a( ){}\n'; w ok.dart 'void ok() {}\n'; }
base_syntax() { w bad1.dart 'void main( {\n'; w bad2.dart 'class {\n}\nvar x = ;\n'; w ok.dart 'void  ok( ){}\n'; w bad3.dart 'var a = 1\nvar b = 2\n'; w many.dart 'void f() { 1 +; 2 +; 3 +; 4 +; 5 +; 6 +; 7 +; 8 +; 9 +; 10 +; 11 +; 12 +; }\n'; }
base_comma() { cp "$IN/comma.dart" c.dart; }
base_opts() { base; w analysis_options.yaml 'formatter:\n  page_width: 40\n  trailing_commas: preserve\n'; cp "$IN/comma.dart" c.dart; }
base_opts_bad() { base; w analysis_options.yaml 'formatter:\n  page_width: 40.5\n  trailing_commas: sometimes\n'; cp "$IN/comma.dart" c.dart; }
base_opts_nonmap() { base; w analysis_options.yaml 'formatter: [1, 2]\n'; cp "$IN/comma.dart" c.dart; }
base_opts_list() { base; w analysis_options.yaml 'formatter:\n  trailing_commas: [a, {b: c}, 1.5, ~]\n'; cp "$IN/comma.dart" c.dart; }
base_opts_null() { base; w analysis_options.yaml 'formatter:\n  trailing_commas:\n'; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_tricky() { base; w analysis_options.yaml '# comment\n---\nformatter: &f\n  page_width: !!int "40"   # tagged\n  trailing_commas: "preserve"\nanalyzer:\n  exclude: |\n    a\n    b\n'; cp "$IN/comma.dart" c.dart; }
base_opts_include() { base; w analysis_options.yaml 'include: inc/base.yaml\nformatter:\n  trailing_commas: preserve\n'; w inc/base.yaml 'formatter:\n  page_width: 50\n  trailing_commas: automate\n'; cp "$IN/comma.dart" c.dart; }
base_opts_include_list() { base; w analysis_options.yaml 'include:\n  - inc/one.yaml\n  - inc/two.yaml\n'; w inc/one.yaml 'formatter:\n  page_width: 50\n'; w inc/two.yaml 'formatter:\n  page_width: 45\n  trailing_commas: preserve\n'; cp "$IN/comma.dart" c.dart; }
base_opts_include_missing() { base; w analysis_options.yaml 'include: inc/nope.yaml\nformatter:\n  page_width: 50\n'; cp "$IN/comma.dart" c.dart; }
base_opts_include_badtype() { base; w analysis_options.yaml 'include: {a: 1}\n'; cp "$IN/comma.dart" c.dart; }
base_opts_include_badlist() { base; w analysis_options.yaml 'include: [a.yaml, 3]\n'; cp "$IN/comma.dart" c.dart; }
base_opts_pkg() {
  base
  w .dart_tool/package_config.json '{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.9"},{"name":"shared","rootUri":"shared","packageUri":"lib/","languageVersion":"3.2"}]}'
  w analysis_options.yaml 'include: package:shared/base.yaml\n'
  w shared/lib/base.yaml 'formatter:\n  page_width: 50\n  trailing_commas: preserve\n'
  cp "$IN/comma.dart" c.dart
}
base_opts_pkg_missing() { base; w .dart_tool/package_config.json '{"configVersion":2,"packages":[]}'; w analysis_options.yaml 'include: package:nope/base.yaml\n'; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_invalid() { base; w analysis_options.yaml 'formatter: [unclosed\n  page_width: 40\n'; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_dupkey() { base; w analysis_options.yaml 'formatter:\n  page_width: 40\nformatter:\n  page_width: 50\n'; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_multidoc() { base; w analysis_options.yaml 'formatter:\n  page_width: 40\n---\nformatter:\n  page_width: 50\n'; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_warning() { base; w analysis_options.yaml '%YAML 1.3\n---\nformatter: {page_width: 40}\n'; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_unknown_directive() { base; w analysis_options.yaml '%FOO bar\n---\nformatter: {page_width: 40}\n'; }
base_opts_yaml_empty() { base; w analysis_options.yaml ''; cp "$IN/comma.dart" c.dart; }
base_opts_yaml_scalar() { base; w analysis_options.yaml 'just a string\n'; cp "$IN/comma.dart" c.dart; }
base_opts_bom() { base; w analysis_options.yaml '\357\273\277formatter:\n  page_width: 40\n'; cp "$IN/comma.dart" c.dart; }
base_opts_latin1() { base; w analysis_options.yaml '# \377\nformatter:\n  page_width: 40\n'; cp "$IN/comma.dart" c.dart; }
base_opts_dir() { base; mkdir analysis_options.yaml; cp "$IN/comma.dart" c.dart; }
base_opts_parent() { w proj/analysis_options.yaml 'formatter:\n  page_width: 40\n'; mkdir -p proj/lib/deep; cp "$IN/comma.dart" proj/lib/deep/x.dart; }
base_pkgcfg_bad() { base; w .dart_tool/package_config.json '{ not json'; }
base_pkgcfg_ver() { base; w .dart_tool/package_config.json '{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}'; w short_new.dart 'class  A{}\n'; w lib/x.dart 'class  A{void  m(){if(a)b();}}\n'; }
base_override_new() { base; w a.dart '// @dart=3.14\nvoid  a(){}\n'; }
base_pkgcfg_new() { base; w .dart_tool/package_config.json '{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.14"}]}'; w lib/x.dart 'class  A{void  m(){if(a)b();}}\n'; }
base_packages_file() { base; w .packages 'app:lib/\n'; w lib/x.dart 'class  A{void  m(){if(a)b();}}\n'; }
base_width_comment() { w w.dart '// dart format width=30\nvoid f() { foo(argumentOne, argumentTwo, argumentThree); }\n'; w off.dart 'void  a( ){}\n// dart format off\nvoid   b( ){ }\n// dart format on\nvoid  c( ){}\n'; w short.dart '// @dart=3.6\nvoid  a( ){}\n'; w short_old.dart '// @dart=2.9\nvoid  a( ){var x=1;}\n'; }
base_selfmt() { w a.dart 'void a() {}\n'; w sub/b.dart 'class B {}\n'; }
base_shortdir() { w s1.dart '// @dart=3.6\nvoid  a( ){}\n'; w s2.dart 'void  a( ){}\n'; w s3.dart '// @dart=3.6\nvoid main( {\n'; }
base_exp() { w r.dart 'var x = (1, 2);\nvoid f() { switch (x) { case (int a, int b): print(a); } }\n'; }
none() { :; }

PASS=0
FAIL=0
FAILED=
sedtime='s/^\(Formatted .*\) in [0-9]\{1,\}\.[0-9]\{1,\} seconds\.$/\1 in T seconds./'

fmt() {
  if [ "$TOOL" = dart ]; then
    "$DART" format "$@"
  else
    # shellcheck disable=SC2086
    env $GOENV "$GO" format "$@"
  fi
}

tree_listing() {
  (cd "$1" && find . -print | sort | while IFS= read -r p; do
    if [ -L "$p" ]; then echo "L $p -> $(readlink "$p")"
    elif [ -d "$p" ]; then echo "D $p $(stat -c %a "$p" 2>/dev/null || stat -f %Lp "$p")"
    else echo "F $p $(stat -c %a "$p" 2>/dev/null || stat -f %Lp "$p") $(cksum <"$p")"
    fi
  done)
}

run_tool() { # run_tool <tool> <dir> <setup> <cmd> <stdin-less>
  TOOL=$1
  export TOOL
  d=$2
  rm -rf "$d"
  mkdir -p "$d"
  (cd "$d" && $3) || { echo "setup failed" >&2; return 1; }
  (cd "$d" && eval "$4" </dev/null) >"$d.out" 2>"$d.err"
  echo $? >"$d.rc"
}

# t <name> <setup fn> <command using fmt> [handoff] [stack] [GOENV=...]
t() {
  name=$1 setup=$2 cmd=$3
  shift 3
  handoff=0 stack=0 GOENV=
  for f in "$@"; do
    case $f in handoff) handoff=1 ;; stack) stack=1 ;; *=*) GOENV=$f ;; esac
  done
  export GOENV
  case $name in *"$filter"*) ;; *) return ;; esac
  a=$work/$name/dart/w
  b=$work/$name/go/w
  mkdir -p "$work/$name"
  run_tool dart "$a" "$setup" "$cmd" || { FAIL=$((FAIL + 1)); FAILED="$FAILED $name"; return; }
  run_tool go "$b" "$setup" "$cmd" || { FAIL=$((FAIL + 1)); FAILED="$FAILED $name"; return; }
  ok=1
  why=
  if [ $handoff = 1 ]; then
    head -1 "$b.err" | grep -q '^dartgo: handing off to dart format: ' || { ok=0; why="$why no hand-off line;"; }
    sed '1d' "$b.err" >"$b.err.n"
  else
    if grep -q '^dartgo: handing off' "$b.err"; then ok=0; why="$why unexpected hand-off;"; fi
    cp "$b.err" "$b.err.n"
  fi
  cp "$a.err" "$a.err.n"
  if [ $stack = 1 ]; then
    for f in "$a.err.n" "$b.err.n"; do awk '/^#0 /{exit} {print}' "$f" >"$f.c"; mv "$f.c" "$f"; done
  fi
  for f in "$a" "$b"; do
    sed "$sedtime" "$f.out" >"$f.out.n"
    tree_listing "$f" >"$f.tree"
  done
  for f in "$a" "$b"; do
    for k in out.n err.n; do
      sed "s#/private$work/$name/[a-z]*/w#ROOT#g; s#$work/$name/[a-z]*/w#ROOT#g" "$f.$k" | sed '/^Waiting for another flutter command/,+1d' >"$f.$k.x"
      mv "$f.$k.x" "$f.$k"
    done
  done
  cmp -s "$a.rc" "$b.rc" || { ok=0; why="$why exit code dart $(cat "$a.rc") dartgo $(cat "$b.rc");"; }
  cmp -s "$a.out.n" "$b.out.n" || { ok=0; why="$why stdout differs;"; }
  cmp -s "$a.err.n" "$b.err.n" || { ok=0; why="$why stderr differs;"; }
  cmp -s "$a.tree" "$b.tree" || { ok=0; why="$why tree differs;"; }
  if [ $ok = 1 ]; then
    PASS=$((PASS + 1))
    echo "ok   $name (exit $(cat "$a.rc"))"
  else
    FAIL=$((FAIL + 1))
    FAILED="$FAILED $name"
    echo "FAIL $name:$why"
    echo "  cmd: $cmd"
    for k in out.n err.n tree; do
      if ! cmp -s "$a.$k" "$b.$k"; then
        echo "  --- $k (< dart, > dartgo)"
        diff "$a.$k" "$b.$k" | head -8 | cut -c1-200 | sed 's/^/  /'
      fi
    done
  fi
}

U=$IN/unfmt.dart
# files and directories
t file_write base 'fmt a.dart'
t file_unchanged base 'fmt ok.dart'
t file_nondart_name base 'fmt notes.txt'
t file_two base 'fmt a.dart ok.dart'
t file_same_twice base 'fmt a.dart a.dart'
t file_dotslash base 'fmt ./a.dart ./sub/../a.dart'
t file_abs_like base 'fmt "$PWD/a.dart" | sed "s#$PWD#PWD#g"'
t dir_dot base 'fmt .'
t dir_named base 'fmt sub'
t dir_slash base 'fmt sub/'
t dir_dotslash base 'fmt ./sub'
t dir_empty base 'fmt empty'
t dir_hidden_explicit base 'fmt .hidden'
t dir_mixed base 'fmt a.dart sub ok.dart empty'
t dir_order base_order 'fmt .'
t dir_order_show base_order 'fmt -o show --show=all .'
t dir_already base_selfmt 'fmt .'
t dir_show_all base_selfmt 'fmt --show=all .'
t missing_path base 'fmt nope.dart'
t missing_and_valid base 'fmt nope.dart a.dart'
t missing_dir_and_valid base 'fmt a.dart nope/ sub'
t links_dir base_links 'fmt .'
t links_follow base_links 'fmt --follow-links .'
t links_follow_show base_links 'fmt --follow-links -o show .'
t link_file_arg base_links 'fmt link_file.dart; ls -l link_file.dart | cut -c1-10'
t link_dir_arg base_links 'fmt link_dir'
t link_dangling_arg base_links 'fmt dangling.dart'
t link_follow_dangling base_links 'fmt --follow-links dangling.dart'
t readonly_file base_ro 'fmt ro.dart'
t readonly_dir_scan base_ro 'fmt .'
t readonly_dir base_ro_dir 'fmt rodir; chmod 755 rodir'
t readonly_show base_ro 'fmt -o show ro.dart'
t syntax_error base_bad 'fmt bad.dart'
t syntax_error_dir base_bad 'fmt .'
t syntax_error_first base_bad 'fmt bad.dart a.dart'
t syntax_error_none base_bad 'fmt -o none bad.dart'
t syntax_error_show base_bad 'fmt -o show .'
t syntax_errors_many base_syntax 'fmt .'
t syntax_errors_json base_syntax 'fmt -o json .'
t encodings_dir base_enc 'fmt --show=all .' stack
t encodings_show base_enc 'fmt -o show bom.dart crlf.dart cr.dart nonl.dart empty.dart ws.dart'
t encoding_latin1 base_enc 'fmt latin1.dart' stack
t encoding_latin1_none base_enc 'fmt -o none latin1.dart ok.dart' stack
t width_comment_and_off base_width_comment 'fmt w.dart off.dart'
t short_style_files base_width_comment 'fmt short.dart short_old.dart'
t short_style_dir base_shortdir 'fmt .'
t experiments_unknown base_exp 'fmt --enable-experiment=nonexistent-feature r.dart'
t experiments_list base_exp 'fmt --enable-experiment=records,patterns r.dart'
t experiments_repeat base_exp 'fmt --enable-experiment=records --enable-experiment=patterns -o show r.dart'
# output, show and summary
t output_show base 'fmt -o show a.dart'
t output_show_long base 'fmt --output=show a.dart ok.dart'
t output_show_all base 'fmt -o show --show=all a.dart ok.dart'
t output_show_changed base 'fmt -o show --show=changed a.dart ok.dart'
t output_show_none_explicit base 'fmt -o show --show=none a.dart ok.dart'
t output_json base 'fmt -o json a.dart ok.dart'
t output_json_show_all base 'fmt -o json --show=all a.dart ok.dart'
t output_json_dir base 'fmt -o json .'
t output_json_summary_explicit base 'fmt -o json --summary=line a.dart'
t output_json_summary_none base 'fmt -o json --summary=none a.dart'
t output_json_summary_profile base 'fmt -o json --summary=profile a.dart'
base_json_escaping() {
  w 'quote"back\slash-é😀.dart' '// <>&/ " \\ \001 \037 \342\200\250 😀\r\nvoid  f( ){}\r\n'
}
t output_json_escaping base_json_escaping 'fmt -o json .'
if [ -n "${FORMAT_PARITY_REAL_ROOT:-}" ]; then
  t output_json_real_files none 'fmt -o json "$FORMAT_PARITY_REAL_ROOT/packages/flutter/lib/src/cupertino/sheet.dart" "$FORMAT_PARITY_REAL_ROOT/packages/flutter/lib/src/cupertino/route.dart" "$FORMAT_PARITY_REAL_ROOT/packages/flutter/test/cupertino/sheet_test.dart"'
fi
t output_none base 'fmt -o none a.dart sub'
t output_none_show_all base 'fmt -o none --show=all a.dart ok.dart'
t output_none_show_none base 'fmt -o none --show=none a.dart'
t output_write_explicit base 'fmt -o write a.dart'
t output_bad base 'fmt -o foo a.dart'
t output_bad_long base 'fmt --output=foo a.dart'
t output_missing_value base 'fmt a.dart -o'
t output_space_value base 'fmt --output show a.dart'
t show_all base 'fmt --show=all a.dart ok.dart'
t show_none base 'fmt --show=none a.dart'
t show_changed base 'fmt --show=changed a.dart ok.dart'
t show_bad base 'fmt --show=some a.dart'
t summary_none base 'fmt --summary=none a.dart'
t summary_line base 'fmt --summary=line a.dart ok.dart'
t summary_profile base 'fmt --summary=profile -o none ok.dart | sed -E "s/^[0-9]+:[0-9]+:[0-9.]+: .*/PROFILE/; s/^\.\.\.[0-9]+ more files? each took less than 10ms\./PROFILE/"' handoff
t summary_profile_stdin base 'fmt --summary=profile < "$U"'
t summary_bad base 'fmt --summary=wordy a.dart'
t summary_no_files base 'fmt empty'
t summary_one_file base 'fmt ok.dart'
t summary_json_default_stdin base 'fmt -o json < "$U"'
t set_exit_changed base 'fmt --set-exit-if-changed a.dart'
t set_exit_unchanged base 'fmt --set-exit-if-changed ok.dart'
t set_exit_none_changed base 'fmt --set-exit-if-changed -o none a.dart'
t set_exit_none_unchanged base 'fmt --set-exit-if-changed -o none ok.dart'
t set_exit_dir base 'fmt --set-exit-if-changed sub'
t set_exit_syntax base_bad 'fmt --set-exit-if-changed bad.dart'
t set_exit_syntax_unchanged base_bad 'fmt --set-exit-if-changed bad.dart ok.dart'
t set_exit_stdin_changed base 'fmt --set-exit-if-changed < "$U"'
t set_exit_stdin_unchanged base 'fmt --set-exit-if-changed < "$IN/fmt.dart"'
t set_exit_missing base 'fmt --set-exit-if-changed nope.dart'
t set_exit_value base 'fmt --set-exit-if-changed=1 a.dart'
# language version, width, commas, indent
t langver_latest base 'fmt --language-version=latest -o show a.dart'
t langver_314 base 'fmt --language-version=3.14 -o show a.dart'
t langver_37 base 'fmt --language-version=3.7 -o show a.dart'
t langver_36 base 'fmt --language-version=3.6 -o show a.dart'
t langver_212 base 'fmt --language-version=2.12 -o show a.dart'
t langver_old base 'fmt --language-version=1.0 -o show a.dart'
t langver_future base 'fmt --language-version=3.99 -o show a.dart'
t langver_future_major base 'fmt --language-version=4.0 -o show a.dart'
t langver_leading_zero base 'fmt --language-version=03.014 -o show a.dart'
t langver_huge base 'fmt --language-version=99999999999999999999.1 -o show a.dart' handoff stack
t langver_bad base 'fmt --language-version=abc a.dart'
t langver_bad_one base 'fmt --language-version=3 a.dart'
t langver_bad_three base 'fmt --language-version=3.2.1 a.dart'
t langver_bad_plus base 'fmt --language-version=3.+2 a.dart'
t langver_bad_space base 'fmt "--language-version= 3.2" a.dart'
t langver_empty base 'fmt --language-version= a.dart'
t langver_file_overrides_dir base_pkgcfg_ver 'fmt -o show lib short_new.dart'
t langver_cli_over_pkg base_pkgcfg_ver 'fmt --language-version=3.14 -o show lib'
t langver_pkg_new base_pkgcfg_new 'fmt -o show lib'
t langver_override_new base_override_new 'fmt -o show a.dart'
t stdin_override_new base_override_new 'fmt < a.dart'
t langver_pkg_bad_json base_pkgcfg_bad 'fmt -o show a.dart' handoff stack
t langver_packages_file base_packages_file 'fmt -o show lib'
t width_80 base_comma 'fmt -o show c.dart'
t width_40 base_comma 'fmt --page-width=40 -o show c.dart'
t width_short_l base_comma 'fmt -l 40 -o show c.dart'
t width_short_l_attached base_comma 'fmt -l40 -o show c.dart'
t width_line_length base_comma 'fmt --line-length=40 -o show c.dart'
t width_both base_comma 'fmt --line-length=40 --page-width=60 -o show c.dart'
t width_both_rev base_comma 'fmt --page-width=60 --line-length=40 -o show c.dart'
t width_hex base_comma 'fmt --page-width=0x28 -o show c.dart'
t width_space base_comma 'fmt "--page-width= 40 " -o show c.dart'
t width_abc base_comma 'fmt --page-width=abc c.dart'
t width_zero base_comma 'fmt --page-width=0 c.dart'
t width_negative base_comma 'fmt --page-width=-5 c.dart'
t width_float base_comma 'fmt --page-width=40.5 c.dart'
t width_huge base_comma 'fmt --page-width=99999999999999999999 c.dart'
t width_one base_comma 'fmt --page-width=1 -o show c.dart'
t width_empty base_comma 'fmt --page-width= c.dart'
t commas_preserve base_comma 'fmt --trailing-commas=preserve -o show c.dart'
t commas_automate base_comma 'fmt --trailing-commas=automate -o show c.dart'
t commas_bad base_comma 'fmt --trailing-commas=maybe -o show c.dart'
t commas_empty base_comma 'fmt --trailing-commas= -o show c.dart'
t indent_2 base_comma 'fmt --indent=2 -o show c.dart'
t indent_short base_comma 'fmt -i 4 -o show c.dart'
t indent_short_attached base_comma 'fmt -i4 -o show c.dart'
t indent_hex base_comma 'fmt --indent=0x3 -o show c.dart'
t indent_bad base_comma 'fmt --indent=x c.dart'
t indent_negative base_comma 'fmt --indent=-1 c.dart'
t indent_negative_zero base_comma 'fmt --indent=-0 -o show c.dart'
t indent_large base_comma 'fmt --indent=100 --page-width=120 -o show c.dart'
t indent_stdin base 'fmt --indent=3 < "$IN/comma.dart"'
t combined_flags base_comma 'fmt -o show -l 50 -i 2 --trailing-commas=preserve --show=all c.dart'
t option_after_path base_comma 'fmt c.dart -o show'
t option_between base_comma 'fmt c.dart --page-width=40 a.dart -o show'
t double_dash base_comma 'fmt -o show -- c.dart'
t double_dash_option_name base 'fmt -o show -- --output'
t repeated_option base_comma 'fmt -o write -o show c.dart'
t repeated_page_width base_comma 'fmt --page-width=40 --page-width=60 -o show c.dart'
# config files
t cfg_options base_opts 'fmt -o show c.dart'
t cfg_options_cli_overrides base_opts 'fmt --page-width=100 --trailing-commas=automate -o show c.dart'
t cfg_options_dir base_opts 'fmt -o show .'
t cfg_options_bad base_opts_bad 'fmt -o show c.dart'
t cfg_options_nonmap base_opts_nonmap 'fmt -o show c.dart'
t cfg_options_list_value base_opts_list 'fmt -o show c.dart'
t cfg_options_null_value base_opts_null 'fmt -o show c.dart'
t cfg_options_tricky_yaml base_opts_yaml_tricky 'fmt -o show c.dart'
t cfg_include base_opts_include 'fmt -o show c.dart'
t cfg_include_list base_opts_include_list 'fmt -o show c.dart'
if [ $before_3_12_2 = 1 ]; then
  t cfg_include_missing base_opts_include_missing 'fmt -o show c.dart' handoff stack
  t cfg_include_missing_twice base_opts_include_missing 'fmt -o show c.dart sub/b.dart' handoff stack
else
  t cfg_include_missing base_opts_include_missing 'fmt -o show c.dart'
  t cfg_include_missing_twice base_opts_include_missing 'fmt -o show c.dart sub/b.dart'
fi
t cfg_include_badtype base_opts_include_badtype 'fmt -o show c.dart'
if [ $before_3_12_2 = 1 ]; then
  t cfg_include_badlist base_opts_include_badlist 'fmt -o show c.dart' handoff stack
  t cfg_include_package base_opts_pkg 'fmt -o show c.dart' handoff stack
else
  t cfg_include_badlist base_opts_include_badlist 'fmt -o show c.dart'
  t cfg_include_package base_opts_pkg 'fmt -o show c.dart'
fi
t cfg_include_package_missing base_opts_pkg_missing 'fmt -o show c.dart'
t cfg_yaml_invalid base_opts_yaml_invalid 'fmt -o show c.dart' handoff stack
t cfg_yaml_duplicate_key base_opts_yaml_dupkey 'fmt -o show c.dart' handoff stack
t cfg_yaml_two_documents base_opts_yaml_multidoc 'fmt -o show c.dart' handoff stack
t cfg_yaml_directive_warning base_opts_yaml_warning 'fmt -o json c.dart' handoff
t cfg_yaml_directive_warning_stdin base_opts_yaml_unknown_directive 'fmt --stdin-name=a.dart -o json < "$U"' handoff
t cfg_yaml_empty base_opts_yaml_empty 'fmt -o show c.dart'
t cfg_yaml_scalar base_opts_yaml_scalar 'fmt -o show c.dart'
t cfg_yaml_bom base_opts_bom 'fmt -o show c.dart'
if [ $before_3_12_2 = 1 ]; then
  t cfg_yaml_latin1 base_opts_latin1 'fmt -o show c.dart' handoff stack
else
  t cfg_yaml_latin1 base_opts_latin1 'fmt -o show c.dart'
fi
t cfg_options_is_dir base_opts_dir 'fmt -o show c.dart'
t cfg_options_parent base_opts_parent 'fmt -o show proj/lib/deep/x.dart'
t cfg_options_parent_stdin base_opts_parent 'fmt --stdin-name=proj/lib/deep/y.dart < "$IN/comma.dart"'
t cfg_yaml_invalid_stdin base_opts_yaml_invalid 'fmt --stdin-name=c.dart < "$IN/comma.dart"' handoff stack
# stdin
t stdin_plain base 'fmt < "$U"'
t stdin_show_all base 'fmt --show=all < "$U"'
t stdin_show_changed base 'fmt --show=changed < "$U"'
t stdin_unchanged base 'fmt < "$IN/fmt.dart"'
t stdin_unchanged_show_all base 'fmt --show=all < "$IN/fmt.dart"'
t stdin_output_none base 'fmt -o none < "$U"'
t stdin_output_none_show base 'fmt -o none --show=all < "$U"'
t stdin_output_json base 'fmt -o json < "$U"'
t stdin_output_json_unchanged base 'fmt -o json < "$IN/fmt.dart"'
t stdin_output_json_show_all base 'fmt -o json --show=all < "$U"'
t stdin_output_write base 'fmt -o write < "$U"'
t stdin_summary_line base 'fmt --summary=line < "$U"'
t stdin_syntax_error base 'fmt < "$IN/bad.dart"'
t stdin_syntax_error_name base 'fmt --stdin-name=lib/x.dart < "$IN/bad.dart"'
t stdin_syntax_error_name_empty base 'fmt --stdin-name= < "$IN/bad.dart"'
t stdin_syntax_error_name_dotslash base 'fmt --stdin-name=./lib/../x.dart < "$IN/bad.dart"'
t stdin_empty base 'fmt < "$IN/empty.dart"'
t stdin_whitespace base 'fmt < "$IN/ws.dart"'
t stdin_no_newline base 'fmt < "$IN/nonl.dart"'
t stdin_crlf base 'fmt < "$IN/crlf.dart" | od -c | head -5'
t stdin_bom base 'fmt < "$IN/bom.dart" | od -c | head -3'
t stdin_bom_json base 'fmt -o json < "$IN/bom.dart"'
t stdin_bom_selection base 'fmt --selection=3:2 -o json < "$IN/bom.dart"'
t stdin_invalid_utf8 base 'fmt < "$IN/latin1.dart"' handoff stack
t stdin_stdin_name base 'fmt --stdin-name=a.dart < "$U"'
t stdin_name_with_paths base 'fmt --stdin-name=a.dart a.dart'
t stdin_name_config base_opts 'fmt --stdin-name=c.dart < "$IN/comma.dart"'
t stdin_name_config_cli base_opts 'fmt --stdin-name=c.dart --page-width=100 < "$IN/comma.dart"'
t stdin_name_pkgcfg base_pkgcfg_ver 'fmt --stdin-name=lib/x.dart < "$IN/short.dart"'
t stdin_langver base 'fmt --language-version=3.6 < "$U"'
t stdin_langver_json base 'fmt --language-version=3.6 -o json < "$U"'
t stdin_short_dart_comment base 'fmt < "$IN/short.dart"'
t stdin_short_dart_comment_json base 'fmt -o json < "$IN/short.dart"'
t stdin_experiments base_exp 'fmt --enable-experiment=records,patterns < r.dart'
t stdin_page_width base 'fmt --page-width=20 < "$IN/comma.dart"'
t stdin_set_exit_json base 'fmt --set-exit-if-changed -o json < "$U"'
# selection
t selection_basic base 'fmt --selection=10:3 -o json < "$U"'
t selection_zero base 'fmt --selection=0:0 -o json < "$U"'
t selection_default_json base 'fmt -o json < "$U"'
t selection_whole base 'fmt --selection=0:29 -o json < "$U"'
t selection_end base 'fmt --selection=29:0 -o json < "$U"'
t selection_unicode base 'fmt --selection=19:4 -o json < "$U"'
t selection_inside_pair base 'fmt --selection=21:1 -o json < "$U"'
t selection_whitespace_only base 'fmt --selection=5:1 -o json < "$U"'
t selection_hex base 'fmt --selection=0xa:0x3 -o json < "$U"'
t selection_spaces base 'fmt "--selection= 10 : 3 " -o json < "$U"'
t selection_show base 'fmt --selection=10:3 < "$U"'
t selection_unchanged base 'fmt --selection=2:3 -o json < "$IN/fmt.dart"'
t selection_crlf base 'fmt --selection=10:5 -o json < "$IN/crlf.dart"'
t selection_move_initial none 'fmt --selection=0:0 -o json < "$IN/selection_moves.dart"'
t selection_move_comment none 'fmt --selection=10:3 -o json < "$IN/selection_moves.dart"'
t selection_move_string none 'fmt --selection=38:2 -o json < "$IN/selection_moves.dart"'
t selection_move_whitespace none 'fmt --selection=34:11 -o json < "$IN/selection_moves.dart"'
t selection_move_block_comment none 'fmt --selection=56:11 -o json < "$IN/selection_moves.dart"'
t selection_move_trailing none 'fmt --selection=74:2 -o json < "$IN/selection_moves.dart"'
t selection_overflow none 'fmt --selection=3:9223372036854775807 -o json < "$U"' handoff stack
t selection_name base_opts 'fmt --selection=10:5 --stdin-name=c.dart -o json < "$IN/comma.dart"'
t selection_with_paths base 'fmt --selection=1:2 a.dart'
t selection_bad_format base 'fmt --selection=abc < "$U"'
t selection_bad_number base 'fmt --selection=a:3 < "$U"'
t selection_bad_length base 'fmt --selection=3:b < "$U"'
t selection_three_parts base 'fmt --selection=1:2:3 < "$U"'
t selection_empty base 'fmt --selection= < "$U"'
t selection_empty_halves base 'fmt --selection=: < "$U"'
t selection_negative_start base 'fmt --selection=-1:3 < "$U"' handoff stack
t selection_negative_length base 'fmt --selection=3:-1 < "$U"' handoff stack
t selection_past_end base 'fmt --selection=100:3 < "$U"' handoff stack
t selection_length_past_end base 'fmt --selection=5:100 < "$U"' handoff stack
t selection_syntax_error base 'fmt --selection=1:2 < "$IN/bad.dart"'
t selection_short_style base 'fmt --selection=15:2 -o json < "$IN/short.dart"'
t selection_short_with_config_warning base_opts_bad 'fmt --stdin-name=c.dart --selection=15:2 -o json < "$IN/short.dart"'
# help, version and usage errors
t help base 'fmt --help'
t help_short base 'fmt -h'
t help_verbose base 'fmt --help --verbose'
t help_verbose_short base 'fmt -hv'
t help_with_bad_option base 'fmt --help --bogus'
t help_with_paths base 'fmt --help a.dart'
t verbose_alone base 'fmt --verbose a.dart'
t verbose_short_alone base 'fmt -v'
t version base 'fmt --version'
t version_verbose base 'fmt --version --verbose'
t version_with_help base 'fmt --version --help'
t unknown_option base 'fmt --bogus a.dart'
t unknown_short base 'fmt -x a.dart'
t unknown_short_combo base 'fmt -hx a.dart'
t unknown_negated base 'fmt --no-set-exit-if-changed a.dart'
t unknown_negated_option base 'fmt --no-output a.dart'
t unknown_negated_flag_unknown base 'fmt --no-bogus a.dart'
t unknown_negated_help base 'fmt --no-help a.dart'
t unknown_option_verbose base 'fmt -v --bogus'
t flag_with_value base 'fmt --follow-links=yes a.dart'
t option_missing_value base 'fmt --page-width'
t option_missing_value_short base 'fmt -l'
t no_paths_stdin_devnull base 'fmt'
t write_from_stdin base 'fmt -o write'
t stdin_name_no_stdin base 'fmt --stdin-name=x.dart a.dart'
t validation_order_json_summary_vs_langver base 'fmt -o json --summary=line --language-version=bad a.dart'
t validation_order_langver_vs_width base 'fmt --language-version=bad --page-width=bad a.dart'
t validation_order_width_vs_commas base 'fmt --page-width=0 --trailing-commas=bad a.dart'
t validation_order_commas_vs_indent base 'fmt --trailing-commas=bad --indent=bad a.dart'
t validation_order_indent_vs_selection base 'fmt --indent=bad --selection=bad a.dart'
t validation_order_selection_vs_write base 'fmt --selection=bad'
t validation_order_verbose_vs_json base 'fmt -v -o json --summary=line a.dart'
t alias_dash_o_attached base 'fmt -oshow a.dart'
t alias_combined_short base 'fmt -oshow -l40 -i2 c.dart'
t alias_long_equals_empty base 'fmt --output= a.dart'
t paths_dash base 'fmt -'
t paths_empty_string base 'fmt ""'
t paths_dir_trailing_dot base 'fmt sub/.'
t paths_double_slash base 'fmt sub//deep'
# version guard
fake=$work/fakeflutter
mkdir -p "$fake/bin/cache/dart-sdk/bin"
printf '3.0.1\n' >"$fake/bin/cache/dart-sdk/version"
cat >"$fake/bin/cache/dart-sdk/bin/dart" <<EOF
#!/bin/sh
if [ "\$1" = --version ]; then
  echo 'Dart SDK version: 3.0.1 (stable)' >&2
  exit 0
fi
exec "$DART" "\$@"
EOF
chmod +x "$fake/bin/cache/dart-sdk/bin/dart"
t guard_other_sdk_files base 'fmt .' handoff "DARTGO_DART= FLUTTER_ROOT=$fake"
t guard_other_sdk_stdin base 'fmt < "$U"' handoff "DARTGO_DART= FLUTTER_ROOT=$fake"
t guard_other_sdk_help base 'fmt --help' handoff "DARTGO_DART= FLUTTER_ROOT=$fake"
t guard_other_sdk_version base 'fmt --version' handoff "DARTGO_DART= FLUTTER_ROOT=$fake"
t guard_other_sdk_usage_error base 'fmt --bogus' handoff "DARTGO_DART= FLUTTER_ROOT=$fake"
pin_sdk=$(sed -n 's/^dart_sdk=//p' internal/formatcli/dart_style.pin)
cat >"$fake/bin/cache/dart-sdk/bin/dart" <<EOF
#!/bin/sh
if [ "\$1" = --version ]; then
  echo 'Dart SDK version: $pin_sdk (stable)' >&2
  exit 0
fi
exit 99
EOF
t guard_same_sdk_native base 'fmt .' "DARTGO_DART= FLUTTER_ROOT=$fake"

echo
echo "format-cli-parity: $PASS passed, $FAIL failed"
if [ "$FAIL" -gt 0 ]; then
  echo "failed:$FAILED" | fold -s -w 120
  exit 1
fi
exit 0
