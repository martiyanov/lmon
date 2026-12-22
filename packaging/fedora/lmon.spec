Name:           lmon
Version:        1.57.2
Release:        1%{?dist}
Summary:        Minimal terminal system monitor
License:        MIT
URL:            https://github.com/martiyanov/lmon
Source0:        %{url}/archive/refs/tags/v%{version}.tar.gz
BuildRequires:  go-rpm-macros
BuildRequires:  golang >= 1.22
%global debug_package %{nil}
%global _build_id_links none

%description
lmon is a lightweight terminal monitor for Linux and macOS. It shows
network latency, gateway latency, CPU usage, load average, memory, swap,
temperature and disk usage as a single color-coded table. It supports
plain digits, colored blocks, hybrid, compact, horizontal and matrix/rain
styles, JSON output and configurable profiles.

%prep
%autosetup -n lmon-%{version}

%build
%gobuild -mod=vendor -o lmon .

%install
install -Dpm0755 lmon %{buildroot}%{_bindir}/lmon

%files
%doc README.md README.ru.md
%license LICENSE
%{_bindir}/lmon

%changelog
* Tue Dec 22 2026 martiyanov <martiyanov@users.noreply.github.com> - 1.57.2-1
- Initial Fedora package.
