package factorytest

// FileFake is a fake filing session: it keeps its prompt and where it ran,
// then, unless $FILE_MODE is nothing, files T-2 on a pushed docs/T-2-file
// branch from a worktree of its own, and removes the worktree.
const FileFake = `#!/bin/sh
cat > "$FILE_OUT/prompt.md"
pwd -P > "$FILE_OUT/pwd"
if [ "$FILE_MODE" != nothing ]; then
  git fetch -q origin
  git worktree add -q --no-track -b docs/T-2-file "$FILE_OUT/wt" origin/main
  cd "$FILE_OUT/wt"
  printf -- '---\nid: T-2\ntitle: a filed idea\nstatus: pending\nkind: feature\npriority: low\nacceptance: ["AC-1 a test reaches it"]\n---\n' > docs/work-items/T-2.md
  git add -A
  git -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -qm "docs(T-2): file work item"
  git push -q -u origin docs/T-2-file
  cd - > /dev/null && git worktree remove "$FILE_OUT/wt"
fi
echo '{"session_id":"f1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`
