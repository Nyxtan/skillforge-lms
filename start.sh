#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
[ -f backend/.env ] || cp backend/.env.example backend/.env
[ -f frontend/.env ] || cp frontend/.env.example frontend/.env
[ -f admin/.env ] || cp admin/.env.example admin/.env
echo "Starting SkillForge on Backend :5105, Frontend :3105, Admin :4105..."
npm start