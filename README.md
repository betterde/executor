# Introduction

Executor is a Go-based job orchestration and process supervision service that bridges external API requests with a Laravel-based PHP execution runtime.

It does not interpret or execute PHP code itself. Instead, it delegates execution to a Laravel application via php artisan commands, while managing lifecycle control, file orchestration, and process monitoring.

# Overview

executor acts as a reliable execution gateway between a distributed service layer (via Restate) and a Laravel application responsible for running PHP scripts.

When a request is received, executor:
1.	Persists the submitted PHP code into a designated workspace directory
2.	Triggers a Laravel Artisan command to execute the code
3.	Monitors the spawned PHP process lifecycle
4.	Tracks execution status, output, and termination signals
5.	Reports execution results back to the upstream service
