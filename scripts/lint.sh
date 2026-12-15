#!/usr/bin/env bash
# 开启 (E)errtrace、(e)errexit、(u)nounset 和 pipefail | inherit_errexit - subshell 继承 errexit | extglob nullglob globstar dotglob: 启用扩展模式、空匹配、递归和隐藏文件 | lastpipe: 在管道中最后一个命令在当前shell中执行 | shift_verbose: 参数shift越界报错
set -Eeuo pipefail
shopt -s inherit_errexit extglob nullglob globstar dotglob lastpipe shift_verbose

cd "$(dirname "$(realpath "${BASH_SOURCE[0]}")")"
cd ..

trap 'rm -f /tmp/.data' EXIT

die() {
	echo "$*" >&2
	exit 1
}

rg_assert() {
	local MSG=$1
	shift
	
	printf "\e[2m%s\e[0m" "rg $*" >&2
	if rg --quiet "$@" ; then
		printf "\r\e[38;5;9m%s\e[0m\n" "rg $*"  >&2
		rg "$@"
		printf "\e[38;5;9m%s\e[0m\n" "rg $*"  >&2
		die "$MSG"
	else
		printf "\r\e[38;5;10m%s\e[0m\n" "rg $*"  >&2
	fi
}

assert_import() {
	local PKG=$1
	local ALLOW=$2
	local MSG=${3:-}
	
	if [[ -z $MSG ]]; then
		MSG="从 $PKG 中引用了不允许的包"
	fi

	rg_assert "$MSG" --pcre2 "--ignore-file=scripts/lint-ignore" "^(?!//).+github.com/gongt/go/(?!$PKG|$ALLOW)" "$PKG"

}

# pkg需要删掉
rg_assert 'x中引用了tools或cmd' --pcre2 "--ignore-file=scripts/lint-ignore" '^(?!//).+github.com/gongt/go/(?!x|internal|pkg)' "x" 

# errors的循环引用很难解决，大部分包都会需要返回错误，但错误需要很多支持，所以暂时不检查internal/errors的引用
# assert_import "internal/errors" "internal/errors"

assert_import "internal" ""
assert_import "x/ifaces" "internal/|internal/errors"
assert_import "x/types" "internal/|internal/errors|x/ifaces"
