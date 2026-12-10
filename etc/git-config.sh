#!/bin/bash

echo "Configuring git..."
git config --global user.name "Nazmus Sayad"
git config --global user.email "87106526+NazmusSayad@users.noreply.github.com"
git config --global --add safe.directory "*"
git config --global --add --bool push.autoSetupRemote true

git config --global core.eol lf
git config --global core.autocrlf false

git config --global pager.diff false
git config --global core.pager diff-delta
git config --global delta.navigate true
git config --global interactive.diffFilter "diff-delta --color-only"

git config --global diff.tool difftastic
git config --global difftool.prompt false
git config --global difftool.difftastic.cmd 'difft "$LOCAL" "$REMOTE"'

git config --global init.defaultBranch main
git config --global advice.addIgnoredFile false
git config --global pull.rebase false

git config --global core.symlinks true
git config --global core.longpaths true
git config --global core.ignorecase false

git config --global core.editor "code --wait"
git config --global core.excludesfile ~/.gitignore
