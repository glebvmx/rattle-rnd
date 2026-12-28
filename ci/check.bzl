# Copyright 2026 Gleb Orlioglo (glebvmx)
# SPDX-License-Identifier: Apache-2.0

"""Request AnTT proof checks without any binary, object or verdict targets."""

load("@rattle//bazel:proofs.bzl", "ProofInfo")

def _check(ctx):
    proof = ctx.attr.library[ProofInfo]
    return [DefaultInfo(files = depset(
        [proof.contracts, proof.theorem],
        transitive = [proof.checks],
    ))]

check_library = rule(
    implementation = _check,
    attrs = {"library": attr.label(mandatory = True, providers = [ProofInfo])},
)
